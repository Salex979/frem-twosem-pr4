package models

type ProcessKey string
type IdempotencyKey string
type CorrelationID string

type Event struct {
	ProcessKey     ProcessKey     `json:"process_key"`
	IdempotencyKey IdempotencyKey `json:"idempotency_key"`
	CorrelationID  CorrelationID  `json:"correlation_id"`
	Action         string         `json:"action"` // start, retry, force_fail_step
}

type Process struct {
	ProcessKey     ProcessKey
	State          string
	FailedStep     string
	BookingID      string
	PaymentID      string
	StepDurations  map[string]int64 // ms
	ProcessedEvents map[IdempotencyKey]bool
}