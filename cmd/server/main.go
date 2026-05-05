package main

import (
	"log"
	"net/http"
	"booking-service/internal/api"
	"booking-service/internal/machine"
	"booking-service/internal/storage"
	"booking-service/internal/observability"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	observability.InitLogger()

	store := storage.NewStore()
	sm := machine.NewStateMachine(store)
	handler := api.NewHandler(sm)

	http.HandleFunc("/event", handler.ProcessEvent)
	http.HandleFunc("/live", handler.HealthLive)
	http.HandleFunc("/ready", handler.HealthReady)
	http.Handle("/metrics", promhttp.Handler())

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
