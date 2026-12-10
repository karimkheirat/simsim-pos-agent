//go:build !go1.21

package slogx

import "golang.org/x/exp/slog"

type (
	Logger         = slog.Logger
	HandlerOptions = slog.HandlerOptions
	Level          = slog.Level
)

const (
	LevelDebug = slog.LevelDebug
	LevelInfo  = slog.LevelInfo
	LevelWarn  = slog.LevelWarn
	LevelError = slog.LevelError
)

var (
	New            = slog.New
	NewJSONHandler = slog.NewJSONHandler
	NewTextHandler = slog.NewTextHandler
	SetDefault     = slog.SetDefault
	Default        = slog.Default
	Warn           = slog.Warn
)
