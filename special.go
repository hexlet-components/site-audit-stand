package main

import (
	"fmt"
	"net/http"
	"strconv"
	"time"
)

const (
	bigSitePages  = 501
	slowSitePages = 40
	slowStep      = 35 * time.Millisecond
)

// slow отвечает с задержкой, чтобы аудит можно было прервать посередине. Задержка растёт с номером
// страницы от 35 мс до 1,4 с. Поэтому результаты приходят по одному, даже если запросить все
// страницы сразу, а таймаут в 2 с не срабатывает.
func slow() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /sitemap.xml", numberedSitemap(slowSitePages))
	ok := document{
		Title: "Медленная страница",
		Text:  []string{"Эта страница отвечает с задержкой. Чем больше номер, тем дольше ответ."},
	}.handler(delivery{compress: true, header: "Cache-Control", value: "max-age=60"})
	mux.HandleFunc("GET /pages/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id < 1 || id > slowSitePages {
			http.NotFound(w, r)
			return
		}
		time.Sleep(time.Duration(id) * slowStep)
		ok(w, r)
	})
	return mux
}

func big() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /sitemap.xml", numberedSitemap(bigSitePages))
	return mux
}

func brokenSitemap() http.Handler { return sitemapOnly("<urlset><url><loc>") }

func emptySitemap() http.Handler { return sitemapOnly(sitemap("")) }

func sitemapOnly(body string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /sitemap.xml", func(w http.ResponseWriter, _ *http.Request) {
		writeXML(w, body)
	})
	return mux
}

func numberedSitemap(count int) http.HandlerFunc {
	paths := make([]string, count)
	for i := range paths {
		paths[i] = fmt.Sprintf("/pages/%d", i+1)
	}
	return func(w http.ResponseWriter, r *http.Request) {
		writeXML(w, sitemap(urlset(r, paths)))
	}
}
