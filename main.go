package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync/atomic"

	"github.com/d-darac/chirpy/internal/database"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type apiConfig struct {
	host           string
	port           int
	filepathRoot   string
	dbURL          string
	fileserverHits atomic.Int32
	db             *database.Queries
}

func main() {
	godotenv.Load()
	port, err := strconv.Atoi(os.Getenv("PORT"))
	if err != nil {
		log.Fatalf("couldn't convert value of PORT env variable: %v", err)
	}

	apiCfg := apiConfig{
		host:         os.Getenv("HOST"),
		port:         port,
		filepathRoot: os.Getenv("FILEPATH_ROOT"),
		dbURL:        os.Getenv("DB_URL"),
	}

	db, err := sql.Open("postgres", apiCfg.dbURL)
	if err != nil {
		log.Fatalf("couln't open database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("couldn't connect to databse: %v", err)
	}

	apiCfg.db = database.New(db)

	mux := http.NewServeMux()

	mux.Handle("/app/", apiCfg.middlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir(apiCfg.filepathRoot)))))
	mux.HandleFunc("GET /api/healthz", handlerReadiness)
	mux.HandleFunc("GET /admin/metrics", apiCfg.handlerMetrics)
	mux.HandleFunc("POST /admin/reset", apiCfg.handlerReset)
	mux.HandleFunc("POST /api/validate_chirp", handlerValidateChirp)

	server := &http.Server{
		Handler: mux,
		Addr:    fmt.Sprintf("%s:%d", apiCfg.host, apiCfg.port),
	}

	fmt.Printf("server listening on port: %d\n", apiCfg.port)
	log.Fatal(server.ListenAndServe())
}
