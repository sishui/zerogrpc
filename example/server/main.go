package main

import (
	"context"
	"errors"
	"io"
	"net"
	"os"

	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/grpclog"
	"google.golang.org/grpc/status"

	"github.com/sishui/zerogrpc"
	"github.com/sishui/zerogrpc/example/api"
	"github.com/sishui/zerogrpc/example/hook"
)

const (
	address      = ":7070"
	requestIDKey = zerogrpc.ContextKey("X-Request-ID")
)

type testServer struct {
	api.UnimplementedTextServiceServer
}

func NewTestServer() api.TextServiceServer {
	return &testServer{}
}

func (s *testServer) TestUnary(ctx context.Context, t *api.TextMessage) (*api.TextMessage, error) {
	log.Info().Ctx(ctx).Msg("receive unary message")
	if t.Content == "" {
		return nil, status.Error(codes.InvalidArgument, "Empty message")
	}
	return t, nil
}

func (s *testServer) TestStream(stream grpc.BidiStreamingServer[api.TextMessage, api.TextMessage]) error {
	log.Info().Ctx(stream.Context()).Msg("receive stream message")
	for {
		msg, err := stream.Recv()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return status.Error(codes.Internal, err.Error())
		}
		err = stream.Send(&api.TextMessage{Content: msg.Content})
		if err != nil {
			return status.Error(codes.Internal, err.Error())
		}
	}
}

func main() {
	zLogger := zerolog.New(zerolog.ConsoleWriter{Out: os.Stdout}).With().Caller().Timestamp().Logger().
		Hook(hook.XResponseHook{XResponseIDKey: requestIDKey})
	log.Logger = zLogger
	grpclog.SetLoggerV2(zerogrpc.Wrap(zLogger, zerogrpc.WithCallerSkip(3)))
	startServer(zLogger)
}

func startServer(zLogger zerolog.Logger) {
	listener, err := net.Listen("tcp", address)
	if err != nil {
		zLogger.Fatal().Err(err).Msg("start server")
	} else {
		zLogger.Info().Msg("start server")
	}
	opts := []logging.Option{
		// logging.WithLogOnEvents(logging.StartCall, logging.FinishCall, logging.PayloadSent, logging.PayloadReceived),
		logging.WithFieldsFromContext(func(ctx context.Context) logging.Fields {
			return logging.ExtractFields(ctx)
		}),
	}
	server := grpc.NewServer(
		zerogrpc.WithUnaryServerMetadataInterceptor(requestIDKey),
		zerogrpc.WithUnaryServerLogInterceptor(zLogger, opts...),
		zerogrpc.WithStreamServerMetadataInterceptor(requestIDKey),
		zerogrpc.WithStreamServerLogInterceptor(zLogger, opts...),
	)

	api.RegisterTextServiceServer(server, NewTestServer())
	if err := server.Serve(listener); err != nil {
		zLogger.Fatal().Err(err).Msg("start server")
	}
}
