package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"sync/atomic"

	"github.com/bistik/chirpy/internal/database"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type apiConfig struct {
	fileServerHits atomic.Int32
	dbQueries      *database.Queries
}

type chirp struct {
	Body string `json:"body"`
}

type errorMessage struct {
	Error string `json:"error"`
}

type CleanChirp struct {
	Body string `json:"cleaned_body"`
}

const chirpLength = 140

func main() {
	godotenv.Load()
	dbUrl := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbUrl)
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}
	dbQueries := database.New(db)
	mux := http.NewServeMux()
	apiCfg := &apiConfig{
		fileServerHits: atomic.Int32{},
		dbQueries:      dbQueries,
	}
	fileServer := http.FileServer(http.Dir("."))
	mux.Handle("/app/", apiCfg.middlewareMetricsInc(http.StripPrefix("/app/", fileServer)))
	mux.HandleFunc("GET /api/healthz", handlerHealth)
	mux.HandleFunc("GET /admin/metrics", apiCfg.handlerMetrics)
	mux.HandleFunc("POST /admin/reset", apiCfg.handlerReset)
	mux.HandleFunc("POST /api/validate_chirp", handlerValidateChirp)
	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}
	log.Printf("HTTP Server is attempting to run, point your client to http://localhost:8080 if all things go smoothly!")
	log.Fatal(server.ListenAndServe())
}
