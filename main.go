// Учебный сайт для проверки аудита. Каждый порт это отдельный сайт со своей картой.
package main

import (
	"log"
	"net/http"
	"os"
	"time"
)

// version совпадает с тегом образа и git-тегом, по которому образ собран.
const version = "1"

func main() {
	// На сервере наружу выводится только магазин, поэтому настраивается только его порт.
	shopPort := os.Getenv("PORT")
	if shopPort == "" {
		shopPort = "8090"
	}
	sites := map[string]http.Handler{
		shopPort: shop(),
		"8091":   slow(),
		"8092":   brokenSitemap(),
		"8093":   emptySitemap(),
		"8094":   big(),
		"8095":   http.NotFoundHandler(),
	}

	failed := make(chan error)
	for port, handler := range sites {
		server := &http.Server{Addr: ":" + port, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
		go func() { failed <- server.ListenAndServe() }()
	}
	log.Printf("версия %s", version)
	log.Fatal(<-failed)
}
