package observability

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	TransitionSuccess = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "booking_transition_success_total",
		Help: "Successful transitions",
	}, []string{"from", "to"})

	TransitionErrors = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "booking_transition_errors_total",
		Help: "Failed transitions",
	}, []string{"from", "to"})

	RetryCount = promauto.NewCounter(prometheus.CounterOpts{
		Name: "booking_retry_total",
		Help: "Total retries",
	})

	CompensationCount = promauto.NewCounter(prometheus.CounterOpts{
		Name: "booking_compensation_total",
		Help: "Total compensations",
	})

	StepDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "booking_step_duration_ms",
		Help:    "Step duration in ms",
		Buckets: []float64{10, 50, 100, 200, 500, 1000},
	}, []string{"step"})
)