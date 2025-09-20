package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/d-darac/chirpy/internal/api"
	"github.com/d-darac/chirpy/internal/database"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	godotenv.Load()
	port, err := strconv.Atoi(os.Getenv("PORT"))
	if err != nil {
		log.Fatalf("couldn't convert value of PORT env variable: %v", err)
	}

	apiCfg := api.ApiConfig{
		Host:         os.Getenv("HOST"),
		Port:         port,
		FilepathRoot: os.Getenv("FILEPATH_ROOT"),
		DbURL:        os.Getenv("DB_URL"),
		Platform:     os.Getenv("PLATFORM"),
		JWTSecret:    os.Getenv("JWT_SECRET"),
		PolkaKey:     os.Getenv("POLKA_KEY"),
	}

	db, err := sql.Open("postgres", apiCfg.DbURL)
	if err != nil {
		log.Fatalf("couln't open database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("couldn't connect to databse: %v", err)
	}

	apiCfg.Db = database.New(db)

	mux := http.NewServeMux()

	mux.Handle("/app/", apiCfg.MiddlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir(apiCfg.FilepathRoot)))))
	mux.HandleFunc("GET /api/healthz", apiCfg.HandlerReadiness)
	mux.HandleFunc("GET /admin/metrics", apiCfg.HandlerMetrics)
	mux.HandleFunc("POST /admin/reset", apiCfg.HandlerReset)
	mux.HandleFunc("POST /api/users", apiCfg.HandlerCreateUser)
	mux.HandleFunc("PUT /api/users", apiCfg.HandlerUpdateUser)
	mux.HandleFunc("POST /api/chirps", apiCfg.HandlerCreateChirp)
	mux.HandleFunc("GET /api/chirps", apiCfg.HandlerGetChirps)
	mux.HandleFunc("GET /api/chirps/{chirpID}", apiCfg.HandlerGetChirpById)
	mux.HandleFunc("DELETE /api/chirps/{chirpID}", apiCfg.HandlerDeleteChirp)
	mux.HandleFunc("POST /api/login", apiCfg.HandlerLogin)
	mux.HandleFunc("POST /api/refresh", apiCfg.HandlerRefresh)
	mux.HandleFunc("POST /api/revoke", apiCfg.HandlerRevoke)
	mux.HandleFunc("POST /api/polka/webhooks", apiCfg.HandlerWebhooks)

	server := &http.Server{
		Handler: mux,
		Addr:    fmt.Sprintf("%s:%d", apiCfg.Host, apiCfg.Port),
	}

	fmt.Printf("server listening on port: %d\n", apiCfg.Port)
	log.Fatal(server.ListenAndServe())
}
