package main

import (
	"log"
	"net/http"

	"github.com/denesis0-0/url-shortener-api/internal/config"
	"github.com/denesis0-0/url-shortener-api/internal/httpapi"
)

func main() {
	cfg := config.Load()

	handler := httpapi.NewHandler()
	router := handler.Routes()

	addr := ":" + cfg.Port

	log.Printf("server started on http://localhost%s", addr)

	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatal(err)
	}
}
