package utils

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/lmittmann/tint"
)

const (
	grey   = "\x1b[2m"
	reset  = "\x1b[0m"
	blue   = "\x1b[34m"
	cyan   = "\x1b[36m"
	green  = "\x1b[32m"
	yellow = "\x1b[33m"
	red    = "\x1b[31m"
)

func New() *slog.Logger {
	logger := slog.New(tint.NewHandler(os.Stdout, &tint.Options{
		Level:     slog.LevelInfo,
		AddSource: false,
	}))

	slog.SetDefault(logger)

	return logger
}

func colorizeStatus(code int) string {
	color := red
	switch {
	case code >= 200 && code < 300:
		color = green
	case code >= 300 && code < 400:
		color = yellow
	case code < 200:
		color = yellow
	}
	return fmt.Sprintf("%s%d%s", color, code, reset)
}

func colorizeMethod(method string) string {
	color := blue
	switch strings.ToUpper(method) {
	case "GET", "HEAD":
		color = green
	case "POST":
		color = cyan
	case "PUT", "PATCH":
		color = yellow
	case "DELETE":
		color = red
	case "OPTIONS":
		color = blue
	}
	return fmt.Sprintf("%s%s%s", color, method, reset)
}

func colorizeDim(v any) string {
	return fmt.Sprintf("%s%v%s", grey, v, reset)
}
