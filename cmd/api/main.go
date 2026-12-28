package main

import (
	"errors"
	"log"
	"net/http"
	"os"

	"github.com/adomascx/Skelbiu_API/internal/defaults"
	"github.com/adomascx/Skelbiu_API/internal/handler"
	"github.com/joho/godotenv"
)

func main() {

	// Docker loads env itself without creating an .env file, so an error here would be redundant
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatal("Bad .env file: ", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", handler.GetHealth)
	mux.HandleFunc("GET /listings", handler.GetListings)

	// HTTP server
	port := os.Getenv("PORT")
	if port == "" {
		port = defaults.Port
	}

	log.Println("Listening on port", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal("Server failed to start:", err)
	}

}
