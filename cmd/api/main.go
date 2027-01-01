package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/adomascx/Skelbiu_API/internal/config"
	"github.com/adomascx/Skelbiu_API/internal/handler"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("could not load config:", err)
	}
	fmt.Printf("Loaded env: \n%+v\n", cfg)

	mux := http.NewServeMux()

	mux.HandleFunc("/health", handler.GetHealth)

	// function closure so we can pass config into the handler
	mux.HandleFunc("GET /listings", func(w http.ResponseWriter, r *http.Request) {
		handler.GetListings(w, r, cfg)
	})

	// HTTP server
	log.Println("Listening on port", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, mux); err != nil {
		log.Fatal("Server failed to start:", err)
	}

}
