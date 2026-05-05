package api

import (
	"encoding/json"
	"net/http"
	"booking-service/internal/models"
	"booking-service/internal/machine"
	"booking-service/internal/observability"
)

type Handler struct {
	sm *machine.StateMachine
}

func NewHandler(sm *machine.StateMachine) *Handler {
	return &Handler{sm: sm}
}

func (h *Handler) ProcessEvent(w http.ResponseWriter, r *http.Request) {
	var event models.Event
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if event.CorrelationID == "" {
		event.CorrelationID = models.CorrelationID(r.Header.Get("X-Correlation-ID"))
	}
	state, err := h.sm.ProcessEvent(event)
	if err != nil && err != machine.ErrIdempotent {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"state": state,
			"error": err.Error(),
		})
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"state": state,
		"idempotent": err == machine.ErrIdempotent,
	})
}

func (h *Handler) HealthLive(w http.ResponseWriter, r *http.Request) {
	if observability.IsLive() {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("alive"))
	} else {
		w.WriteHeader(http.StatusServiceUnavailable)
	}
}

func (h *Handler) HealthReady(w http.ResponseWriter, r *http.Request) {
	if observability.IsReady() {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ready"))
	} else {
		w.WriteHeader(http.StatusServiceUnavailable)
	}
}