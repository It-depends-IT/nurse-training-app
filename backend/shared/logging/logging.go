package logging

import (
	"log/slog"
	"os"
)

func New(service string) *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stdout, nil)).With("service", service)
}
