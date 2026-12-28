package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

func urlset(r *http.Request, paths []string) string {
	// За прокси с HTTPS адреса карты должны быть с https, иначе аудит примет их за чужие.
	scheme := "http"
	if r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	var b strings.Builder
	for _, path := range paths {
		fmt.Fprintf(&b, "<url><loc>%s://%s%s</loc></url>\n", scheme, r.Host, path)
	}
	return b.String()
}

func sitemap(urls string) string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
` + urls + "</urlset>\n"
}

func writeXML(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "application/xml")
	_, _ = io.WriteString(w, body)
}
