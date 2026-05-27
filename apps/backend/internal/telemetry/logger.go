package telemetry

import "log/slog"

func Logger() *slog.Logger {
	return slog.Default()
}
