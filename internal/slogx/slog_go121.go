//go:build go1.21

// Package slogx re-exports the structured logger the agent uses. With
// Go 1.21+ it is the standard library's log/slog; the Windows 7 build is
// made with Go 1.20 (the last Go that runs on Windows 7), which has no
// log/slog, so slog_go120.go points at golang.org/x/exp/slog, the same API.
package slogx

import "log/slog"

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
