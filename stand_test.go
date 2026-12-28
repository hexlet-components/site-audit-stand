package main

import (
	"cmp"
	"encoding/xml"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"
)

// Аудит ниже повторяет правила проекта «Аудит доставки страниц»: текстом от 1024 байт считается
// то, что стоит сжимать, а после десяти редиректов страница недоступна.
const (
	minCompressed = 1024
	maxRedirects  = 10
)

func start(t *testing.T, handler http.Handler) string {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server.URL
}

type response struct {
	status int
	header http.Header
	body   string
}

// get не распаковывает ответ и не ходит по редиректам. Лишние заголовки приходят в extra.
func get(t *testing.T, address string, extra map[string]string) response {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, address, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Accept-Encoding", "gzip")
	for name, value := range extra {
		req.Header.Set(name, value)
	}
	client := &http.Client{
		Timeout:       3 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response{resp.StatusCode, resp.Header, string(body)}
}

func sitemapURLs(t *testing.T, site string, extra map[string]string) []string {
	t.Helper()
	resp := get(t, site+"/sitemap.xml", extra)
	if resp.status != http.StatusOK {
		t.Fatalf("карта сайта: статус %d, нужен 200", resp.status)
	}
	var sitemap struct {
		XMLName xml.Name `xml:"urlset"`
		URLs    []string `xml:"url>loc"`
	}
	if err := xml.Unmarshal([]byte(resp.body), &sitemap); err != nil {
		t.Fatalf("карта сайта не разбирается: %v", err)
	}
	return sitemap.URLs
}

// audit проверяет одну страницу так, как это делает система студента.
func audit(t *testing.T, address string) string {
	t.Helper()
	current, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}
	redirects := 0
	resp := get(t, address, nil)
	for ; resp.status == http.StatusMovedPermanently; redirects++ {
		if redirects == maxRedirects {
			return "unavailable"
		}
		if current, err = current.Parse(resp.header.Get("Location")); err != nil {
			t.Fatal(err)
		}
		resp = get(t, current.String(), nil)
	}
	if resp.status >= 500 || resp.status == http.StatusTooManyRequests {
		return "unavailable"
	}

	result := []string{fmt.Sprint(resp.status)}
	if resp.status == http.StatusOK {
		mediaType, _, _ := mime.ParseMediaType(resp.header.Get("Content-Type"))
		if cmp.Or(resp.header.Get("Cache-Control"), resp.header.Get("ETag")) == "" {
			result = append(result, "missing-cache-headers")
		}
		if strings.HasPrefix(mediaType, "text/") && len(resp.body) >= minCompressed &&
			resp.header.Get("Content-Encoding") == "" {
			result = append(result, "missing-compression")
		}
	}
	switch {
	case redirects == 1:
		result = append(result, "redirect-in-sitemap")
	case redirects > 1:
		result = append(result, "redirect-chain")
	}
	return strings.Join(result, " ")
}

// Отчёт версии 2, магазин после релиза. Отчёт версии 1 лежит под git-тегом 1. На эти ответы
// опираются проекты, менять их в выпущенной версии нельзя.
var shopReport = []string{
	"/ 200",
	"/about 200",
	"/broken unavailable",
	"/catalog 200 missing-compression",
	"/contacts 200 redirect-in-sitemap",
	"/delivery 200 missing-cache-headers",
	"/etag unavailable",
	"/limited 200",
	"/logo.png 404",
	"/loop unavailable",
	"/missing 404",
	"/news 200 missing-cache-headers",
	"/old-news 200 missing-cache-headers redirect-in-sitemap",
	"/promo 200 redirect-in-sitemap",
	"/sale 200",
}

func TestShopReport(t *testing.T) {
	site := start(t, shop())

	var got []string
	for _, address := range sitemapURLs(t, site, nil) {
		if path, own := strings.CutPrefix(address, site); own {
			got = append(got, path+" "+audit(t, address))
		}
	}
	slices.Sort(got)
	if got = slices.Compact(got); !slices.Equal(got, shopReport) {
		t.Errorf("отчёт\n  %s\nнужен\n  %s", strings.Join(got, "\n  "), strings.Join(shopReport, "\n  "))
	}
}

func TestShopSitemapHasRepeatAndForeignAddress(t *testing.T) {
	site := start(t, shop())
	urls := sitemapURLs(t, site, nil)

	if len(urls) != 17 {
		t.Errorf("в карте %d адресов, нужно 17", len(urls))
	}
	repeats := 0
	foreign := 0
	for _, address := range urls {
		if address == site+"/catalog" {
			repeats++
		}
		if parsed, err := url.Parse(address); err != nil || "http://"+parsed.Host != site {
			foreign++
		}
	}
	if repeats != 2 || foreign != 1 {
		t.Errorf("/catalog встречается %d раз, чужих адресов %d, нужно 2 и 1", repeats, foreign)
	}
}

func TestSitemapFollowsProxyScheme(t *testing.T) {
	site := start(t, shop())
	want := strings.Replace(site, "http://", "https://", 1) + "/"
	if got := sitemapURLs(t, site, map[string]string{"X-Forwarded-Proto": "https"})[0]; got != want {
		t.Errorf("за HTTPS первый адрес карты %s, нужен %s", got, want)
	}
}

// Сжатие проверяют только у текста от 1024 байт, поэтому длина страниц влияет на отчёт.
func TestPageSizes(t *testing.T) {
	site := start(t, shop())
	for path, long := range map[string]bool{
		"/": true, "/catalog": true, "/delivery": true, "/about": true, "/news": true,
		"/promo-2026": true, "/sale": true, "/limited": false,
	} {
		body := get(t, site+path, map[string]string{"Accept-Encoding": "identity"}).body
		if got := len(body) >= minCompressed; got != long {
			t.Errorf("%s: %d байт, длиннее 1024 должно быть %t", path, len(body), long)
		}
	}
}

func TestHomeDescribesEveryPage(t *testing.T) {
	site := start(t, shop())
	body := get(t, site, map[string]string{"Accept-Encoding": "identity"}).body
	for _, line := range shopReport {
		path, _, _ := strings.Cut(line, " ")
		if !strings.Contains(body, `<td><a href="`+path+`">`) {
			t.Errorf("на главной нет страницы %s", path)
		}
	}
	if !strings.Contains(body, "в версии "+version+"<") {
		t.Errorf("на главной нет версии %s", version)
	}
}

func TestShopAssets(t *testing.T) {
	site := start(t, shop())
	for path, contentType := range map[string]string{"/style.css": "text/css; charset=utf-8"} {
		resp := get(t, site+path, nil)
		if got := resp.header.Get("Content-Type"); resp.status != http.StatusOK || got != contentType {
			t.Errorf("%s: статус %d, тип %s, нужны 200 и %s", path, resp.status, got, contentType)
		}
	}
}

func TestSpecialSitemaps(t *testing.T) {
	for name, tc := range map[string]struct {
		handler http.Handler
		count   int
	}{
		"медленный сайт": {slow(), 40},
		"большая карта":  {big(), 501},
		"пустая карта":   {emptySitemap(), 0},
	} {
		if got := len(sitemapURLs(t, start(t, tc.handler), nil)); got != tc.count {
			t.Errorf("%s: адресов %d, нужно %d", name, got, tc.count)
		}
	}

	body := get(t, start(t, brokenSitemap())+"/sitemap.xml", nil).body
	if err := xml.Unmarshal([]byte(body), new(struct{})); err == nil {
		t.Error("повреждённая карта разобралась без ошибки")
	}
}

// Задержки подобраны под таймаут 2 с из проекта, самая долгая страница обязана в него уложиться.
func TestSlowPages(t *testing.T) {
	site := start(t, slow())
	for path, delay := range map[string]time.Duration{"/pages/1": 35 * time.Millisecond, "/pages/40": 1400 * time.Millisecond} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			began := time.Now()
			if got := audit(t, site+path); got != "200" {
				t.Errorf("результат %q, нужен 200 без находок", got)
			}
			if took := time.Since(began); took < delay || took > delay+500*time.Millisecond {
				t.Errorf("ответ занял %s, нужно около %s", took, delay)
			}
		})
	}
	if got := audit(t, site+"/pages/41"); got != "404" {
		t.Errorf("страница 41: %q, нужен 404", got)
	}
}
