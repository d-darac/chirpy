package main

import (
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
)

const HOST = ""
const PORT = 8080
const FILEPATH_ROOT = "."

type apiConfig struct {
	fileserverHits atomic.Int32
}

func main() {
	apiCfg := apiConfig{}

	mux := http.NewServeMux()

	mux.Handle("/app/", apiCfg.middlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir(FILEPATH_ROOT)))))
	mux.HandleFunc("/healthz", handlerReadiness)
	mux.HandleFunc("/metrics", apiCfg.handlerMetrics)
	mux.HandleFunc("/reset", apiCfg.handlerReset)

	server := &http.Server{
		Handler: mux,
		Addr:    fmt.Sprintf("%s:%d", HOST, PORT),
	}

	fmt.Printf("server listening on port: %d\n", PORT)
	log.Fatal(server.ListenAndServe())
}
