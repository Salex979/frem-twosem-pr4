package machine

import (
	"booking-service/internal/models"
	"booking-service/internal/observability"
)

func CompensateStep(process *models.Process, failedStep string, cid models.CorrelationID) {
	switch failedStep {
	case "booking":
		observability.Logger.Info("compensating booking", "booking_id", process.BookingID)
		process.BookingID = ""
	case "payment":
		observability.Logger.Info("compensating payment", "payment_id", process.PaymentID)
		process.PaymentID = ""
	}
	observability.CompensationCount.Inc()
	observability.LogCompensation(process.ProcessKey, cid, failedStep)
}
