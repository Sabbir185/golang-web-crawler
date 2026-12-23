package logger

import (
	"log/slog"
	"os"

	"github.com/Sabbir185/crawling/config"
)

func Setup(obs config.Observability, production bool) {
	level := slog.LevelInfo
	switch obs.LogLevel {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}

	opts := &slog.HandlerOptions{Level: level}
	var handler slog.Handler
	if obs.LogFormat == "json" || (obs.LogFormat == "" && production) {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}
	slog.SetDefault(slog.New(handler))
}

