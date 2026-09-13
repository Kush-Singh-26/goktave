package logger

import (
	"log/slog"
	"os"
	"path/filepath"
)

// L is the global structured logger, initialised by Init.
var L *slog.Logger

// Init creates a JSON file logger at configDir/goktave.log and assigns it to L.
// It returns a close function that should be deferred.
func Init(configDir string) (func(), error) {
	if configDir == "" {
		configDir = "."
	}
	logPath := filepath.Join(configDir, "goktave.log")
	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}

	L = slog.New(slog.NewJSONHandler(f, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))

	return func() {
		f.Close()
	}, nil
}
