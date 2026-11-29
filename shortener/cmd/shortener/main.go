// Command shortener runs the link-shortener HTTP service.
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/MedhatSedhom/link-shortener-go-ruby/shortener/internal/api"
	"github.com/MedhatSedhom/link-shortener-go-ruby/shortener/internal/store"
)

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	addr := env("ADDR", ":8080")
	st, err := store.Open(env("DB_PATH", "links.db"))
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer st.Close()

	srv := &http.Server{
		Addr:              addr,
		Handler:           (&api.Server{Store: st, BaseURL: env("BASE_URL", "http://localhost:8080")}).Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("shortener listening on %s", addr)
	log.Fatal(srv.ListenAndServe())
}
