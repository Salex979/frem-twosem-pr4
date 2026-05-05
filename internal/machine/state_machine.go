package machine

import (
	"errors"
	"fmt"
	"time"
	"booking-service/internal/models"
	"booking-service/internal/storage"
	"booking-service/internal/observability"
)

var (
	ErrIdempotent = errors.New("duplicate event ignored")
	ErrStepFailed = errors.New("simulated step failure")
)

type StateMachine struct {
	store *storage.Store
}

func NewStateMachine(store *storage.Store) *StateMachine {
	return &StateMachine{store: store}
}

func (sm *StateMachine) ProcessEvent(event models.Event) (string, error) {
	start := time.Now()
	process, exists := sm.store.Get(event.ProcessKey)
	if !exists {
		process = &models.Process{
			ProcessKey:      event.ProcessKey,
			State:           "IDLE",
			StepDurations:   make(map[string]int64),
			ProcessedEvents: make(map[models.IdempotencyKey]bool),
		}
	}

	// Идемпотентность
	if process.ProcessedEvents[event.IdempotencyKey] {
		observability.LogRetry(event.ProcessKey, event.CorrelationID, process.State)
		observability.RetryCount.Inc()
		return process.State, ErrIdempotent
	}

	oldState := process.State
	var newState string
	var stepErr error

	switch process.State {
	case "IDLE":
		newState, stepErr = sm.doBooking(process, event)
	case "BOOKING":
		newState, stepErr = sm.doPayment(process, event)
	case "PAYMENT":
		newState, stepErr = sm.doConfirmation(process, event)
	case "CONFIRMATION":
		newState, stepErr = sm.doComplete(process, event)
	default:
		return process.State, nil
	}

	if stepErr != nil && stepErr == ErrStepFailed {
		observability.TransitionErrors.WithLabelValues(oldState, "COMPENSATION").Inc()
		CompensateStep(process, process.FailedStep, event.CorrelationID)
		process.State = "IDLE"
		process.FailedStep = ""
		observability.LogTransition(event.ProcessKey, event.CorrelationID, oldState, "IDLE", "compensation after failure")
		return process.State, stepErr
	}

	if stepErr != nil {
		return oldState, stepErr
	}

	// record step duration
	dur := time.Since(start).Milliseconds()
	process.StepDurations[newState] = dur
	observability.StepDuration.WithLabelValues(newState).Observe(float64(dur))

	process.State = newState
	process.ProcessedEvents[event.IdempotencyKey] = true
	sm.store.Set(process)

	observability.TransitionSuccess.WithLabelValues(oldState, newState).Inc()
	observability.LogTransition(event.ProcessKey, event.CorrelationID, oldState, newState, "ok")
	return newState, nil
}

func (sm *StateMachine) doBooking(process *models.Process, event models.Event) (string, error) {
	if event.Action == "force_fail_step" {
		process.FailedStep = "booking"
		return "", ErrStepFailed
	}
	process.BookingID = fmt.Sprintf("book_%s", event.ProcessKey)
	return "BOOKING", nil
}

func (sm *StateMachine) doPayment(process *models.Process, event models.Event) (string, error) {
	if event.Action == "force_fail_step" {
		process.FailedStep = "payment"
		return "", ErrStepFailed
	}
	process.PaymentID = fmt.Sprintf("pay_%s", event.ProcessKey)
	return "PAYMENT", nil
}

func (sm *StateMachine) doConfirmation(process *models.Process, event models.Event) (string, error) {
	// этот шаг падает с вероятностью 50% (имитация сбоя)
	if event.Action == "force_fail_step" || (event.Action == "" && time.Now().UnixNano()%2 == 0) {
		process.FailedStep = "confirmation"
		return "", ErrStepFailed
	}
	return "CONFIRMATION", nil
}

func (sm *StateMachine) doComplete(process *models.Process, event models.Event) (string, error) {
	return "COMPLETED", nil
}
