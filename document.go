package main

import (
	"bytes"
	"compress/gzip"
	"embed"
	"html/template"
	"net/http"
	"strings"
)

//go:embed web/layout.html web/style.css web/logo.png
var web embed.FS

var layout = template.Must(template.ParseFS(web, "web/layout.html"))

// document это содержимое страницы. Expected заполнен только на главной.
type document struct {
	Title    string
	Text     []string
	Expected []shopPage
	Version  string
}

// delivery задаёт то, что проверяет аудит: сжатие и заголовок кеширования.
type delivery struct {
	compress      bool
	header, value string
}

func (d document) handler(how delivery) http.HandlerFunc {
	var body bytes.Buffer
	if err := layout.Execute(&body, d); err != nil {
		panic(err)
	}
	return serve("text/html; charset=utf-8", body.Bytes(), how)
}

func asset(name, contentType string, how delivery) http.HandlerFunc {
	body, err := web.ReadFile("web/" + name)
	if err != nil {
		panic(err)
	}
	return serve(contentType, body, how)
}

// serve сжимает ответ для клиентов, которые прислали Accept-Encoding: gzip, если это разрешает
// delivery.
func serve(contentType string, body []byte, how delivery) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", contentType)
		if how.header != "" {
			w.Header().Set(how.header, how.value)
		}
		if how.compress && strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			w.Header().Set("Content-Encoding", "gzip")
			gz := gzip.NewWriter(w)
			defer func() { _ = gz.Close() }()
			_, _ = gz.Write(body)
			return
		}
		_, _ = w.Write(body)
	}
}
