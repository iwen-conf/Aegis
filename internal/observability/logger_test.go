package observability

import "testing"

func TestLoggerInfoAndErrorDoNotPanic(t *testing.T) {
	logger := NewLogger()
	if logger == nil || logger.inner == nil {
		t.Fatal("expected logger to be initialized")
	}

	logger.Info("service.starting", "addr", ":8080")
	logger.Error("service.failed", "reason", "test")
}
