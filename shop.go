package main

import (
	"net/http"
	"strings"
)

// shopPage описывает страницу карты сайта и то, что о ней должен сказать аудит. Описание
// показывает главная страница.
type shopPage struct {
	Path, Answer, Verdict string
}

var shopPages = []shopPage{
	{"/", "200", "Замечаний нет"},
	{"/catalog", "200", "Замечаний нет"},
	{"/contacts", "200", "Замечаний нет, ответ короче 1024 байт можно не сжимать"},
	{"/etag", "200", "Замечаний нет, для кеша отдан ETag"},
	{"/old-catalog", "301, затем 200", "Редирект на /catalog"},
	{"/promo", "301, 301, затем 200", "Цепочка редиректов"},
	{"/about", "200", "Нет сжатия"},
	{"/news", "200", "Нет заголовков кеширования"},
	{"/old-news", "301, затем 200", "Редирект на /news, у неё нет заголовков кеширования"},
	{"/logo.png", "200", "Замечаний нет, картинка уже сжата"},
	{"/missing", "404", "Страницы нет"},
	{"/broken", "500", "Страница недоступна"},
	{"/limited", "429", "Страница недоступна"},
	{"/loop", "301 без конца", "Страница недоступна, редирект ведёт сам на себя"},
}

// shop содержит все виды находок и страницы без них.
func shop() http.Handler {
	mux := http.NewServeMux()
	paths := make([]string, 0, len(shopPages)+1)
	for _, page := range shopPages {
		paths = append(paths, page.Path)
	}
	paths = append(paths, "/catalog")
	mux.HandleFunc("GET /sitemap.xml", func(w http.ResponseWriter, r *http.Request) {
		writeXML(w, sitemap(urlset(r, paths)+"<url><loc>http://other.example/page</loc></url>\n"))
	})

	good := delivery{compress: true, header: "Cache-Control", value: "max-age=60"}
	plain := delivery{header: "Cache-Control", value: "max-age=60"}
	page := func(pattern string, how delivery, title string, text ...string) {
		mux.HandleFunc("GET "+pattern, document{Title: title, Text: text}.handler(how))
	}
	redirect := func(from, to string) {
		mux.Handle("GET "+from, http.RedirectHandler(to, http.StatusMovedPermanently))
	}
	fail := func(path string, status int) {
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, http.StatusText(status), status)
		})
	}

	mux.HandleFunc("GET /{$}", document{
		Title:    "Учебный сайт для аудита",
		Text:     []string{"Это выдуманный магазин чая, на котором проверяют программы аудита. Часть страниц сломана намеренно."},
		Expected: shopPages,
		Version:  version,
	}.handler(good))
	mux.HandleFunc("GET /style.css", asset("style.css", "text/css; charset=utf-8", good))
	mux.HandleFunc("GET /logo.png", asset("logo.png", "image/png", plain))

	page("/catalog", good, "Каталог", catalogText...)
	page("/contacts", plain, "Контакты", "Пишите на shop@example.com.")
	page("/etag", delivery{compress: true, header: "ETag", value: `"v1"`}, "Доставка", deliveryText...)
	page("/about", plain, "О магазине", aboutText...)
	page("/news", delivery{compress: true}, "Новости", newsText...)
	page("/promo-2026", good, "Акция 2026 года", promoText...)

	redirect("/old-catalog", "/catalog")
	redirect("/old-news", "/news")
	redirect("/promo", "/promo-2025")
	redirect("/promo-2025", "/promo-2026")
	redirect("/loop", "/loop")

	fail("/broken", http.StatusInternalServerError)
	fail("/limited", http.StatusTooManyRequests)
	return mux
}

// paragraphs делит текст на абзацы по пустой строке.
func paragraphs(text string) []string {
	return strings.Split(strings.TrimSpace(text), "\n\n")
}
