// Package hook provides zerolog hooks for extracting request and response IDs from context.
package hook

import (
	"github.com/rs/zerolog"
	"github.com/sishui/zerogrpc"
)

type XRequestIDHook struct {
	XRequestIDKey zerogrpc.ContextKey
}

func (h XRequestIDHook) Run(e *zerolog.Event, _ zerolog.Level, _ string) {
	ctx := e.GetCtx()
	if ctx == nil || h.XRequestIDKey == "" {
		return
	}
	if id, ok := ctx.Value(h.XRequestIDKey).(string); ok && id != "" {
		e.Str(string(h.XRequestIDKey), id)
	}
}

type XResponseHook struct {
	XResponseIDKey zerogrpc.ContextKey
}

func (h XResponseHook) Run(e *zerolog.Event, _ zerolog.Level, _ string) {
	ctx := e.GetCtx()
	if ctx == nil || h.XResponseIDKey == "" {
		return
	}
	if id, ok := ctx.Value(h.XResponseIDKey).(string); ok && id != "" {
		e.Str(string(h.XResponseIDKey), id)
	}
}
