package observability

import (
	"log/slog"
	"os"
	"booking-service/internal/models"
)

var Logger *slog.Logger

func InitLogger() {
	Logger = slog.New(slog.NewJSONHandler(os.Stdout, nil))
}

func LogTransition(pid models.ProcessKey, cid models.CorrelationID, from, to, reason string) {
	Logger.Info("state_transition",
		"process_key", pid,
		"correlation_id", cid,
		"from", from,
		"to", to,
		"reason", reason,
	)
}

func LogRetry(pid models.ProcessKey, cid models.CorrelationID, step string) {
	Logger.Warn("retry",
		"process_key", pid,
		"correlation_id", cid,
		"step", step,
	)
}

func LogCompensation(pid models.ProcessKey, cid models.CorrelationID, step string) {
	Logger.Error("compensation",
		"process_key", pid,
		"correlation_id", cid,
		"compensated_step", step,
	)
}