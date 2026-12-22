// Package zerogrpc provides zerolog logging adapters and metadata interceptors for gRPC.
package zerogrpc

import (
	"context"
	"fmt"

	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/grpclog"
)

type (
	ContextKey string

	wrappedLogger struct {
		base       zerolog.Logger
		callerSkip int
	}
	Option func(o *wrappedLogger)
)

func WithCallerSkip(count int) Option {
	return func(o *wrappedLogger) {
		o.callerSkip = count
	}
}

func InterceptorLogger(l zerolog.Logger) logging.Logger {
	return logging.LoggerFunc(func(ctx context.Context, lvl logging.Level, msg string, fields ...any) {
		switch lvl {
		case logging.LevelDebug:
			l.Debug().Ctx(ctx).Fields(fields).Msg(msg)
		case logging.LevelInfo:
			l.Info().Ctx(ctx).Fields(fields).Msg(msg)
		case logging.LevelWarn:
			l.Warn().Ctx(ctx).Fields(fields).Msg(msg)
		case logging.LevelError:
			l.Error().Ctx(ctx).Fields(fields).Msg(msg)
		default:
			panic(fmt.Sprintf("unknown level %v", lvl))
		}
	})
}

func WithUnaryClientLogInterceptor(l zerolog.Logger, opts ...logging.Option) grpc.DialOption {
	return grpc.WithChainUnaryInterceptor(logging.UnaryClientInterceptor(InterceptorLogger(l), opts...))
}

func WithStreamClientLogInterceptor(l zerolog.Logger, opts ...logging.Option) grpc.DialOption {
	return grpc.WithChainStreamInterceptor(logging.StreamClientInterceptor(InterceptorLogger(l), opts...))
}

func WithUnaryServerLogInterceptor(l zerolog.Logger, opts ...logging.Option) grpc.ServerOption {
	return grpc.ChainUnaryInterceptor(logging.UnaryServerInterceptor(InterceptorLogger(l), opts...))
}

func WithStreamServerLogInterceptor(l zerolog.Logger, opts ...logging.Option) grpc.ServerOption {
	return grpc.ChainStreamInterceptor(logging.StreamServerInterceptor(InterceptorLogger(l), opts...))
}

func Wrap(zLogger zerolog.Logger, opts ...Option) grpclog.LoggerV2 {
	w := &wrappedLogger{base: zLogger}
	for _, opt := range opts {
		opt(w)
	}
	if w.callerSkip == 0 {
		w.base = zLogger
	} else {
		w.base = zLogger.With().
			CallerWithSkipFrameCount(w.callerSkip).
			Logger()
	}
	return w
}

func (w *wrappedLogger) Info(args ...any) {
	w.base.Info().Msg(fmt.Sprint(args...))
}

func (w *wrappedLogger) Infoln(args ...any) {
	w.base.Info().Msg(fmt.Sprint(args...))
}

func (w *wrappedLogger) Infof(format string, args ...any) {
	w.base.Info().Msgf(format, args...)
}

func (w *wrappedLogger) Warning(args ...any) {
	w.base.Warn().Msg(fmt.Sprint(args...))
}

func (w *wrappedLogger) Warningln(args ...any) {
	w.base.Warn().Msg(fmt.Sprint(args...))
}

func (w *wrappedLogger) Warningf(format string, args ...any) {
	w.base.Warn().Msgf(format, args...)
}

func (w *wrappedLogger) Error(args ...any) {
	w.base.Error().Msg(fmt.Sprint(args...))
}

func (w *wrappedLogger) Errorln(args ...any) {
	w.base.Error().Msg(fmt.Sprint(args...))
}

func (w *wrappedLogger) Errorf(format string, args ...any) {
	w.base.Error().Msgf(format, args...)
}

func (w *wrappedLogger) Fatal(args ...any) {
	w.base.Fatal().Msg(fmt.Sprint(args...))
}

func (w *wrappedLogger) Fatalln(args ...any) {
	w.base.Fatal().Msg(fmt.Sprint(args...))
}

func (w *wrappedLogger) Fatalf(format string, args ...any) {
	w.base.Fatal().Msgf(format, args...)
}

func (w *wrappedLogger) V(level int) bool {
	switch level {
	case 0:
		return zerolog.InfoLevel <= zerolog.GlobalLevel()
	case 1:
		return zerolog.WarnLevel <= zerolog.GlobalLevel()
	case 2:
		return zerolog.ErrorLevel <= zerolog.GlobalLevel()
	case 3:
		return zerolog.FatalLevel <= zerolog.GlobalLevel()
	default:
		return zerolog.DebugLevel <= zerolog.GlobalLevel()
	}
}
