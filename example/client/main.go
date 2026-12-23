package main

import (
	"context"
	"errors"
	"io"
	"os"
	"strconv"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/backoff"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/grpclog"

	"github.com/sishui/zerogrpc"
	"github.com/sishui/zerogrpc/example/api"
	"github.com/sishui/zerogrpc/example/hook"
)

const (
	address      = "localhost:7070"
	requestIDKey = zerogrpc.ContextKey("X-Request-ID")
)

func createClient(zLogger zerolog.Logger) (*grpc.ClientConn, api.TextServiceClient) {
	conn, err := grpc.NewClient(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithConnectParams(grpc.ConnectParams{
			Backoff: backoff.Config{
				BaseDelay:  time.Millisecond * 100,
				Multiplier: 1.6,
				Jitter:     0.2,
				MaxDelay:   time.Second * 5,
			},
			MinConnectTimeout: 5 * time.Second,
		}),
		zerogrpc.WithUnaryClientLogInterceptor(log.Logger),
		zerogrpc.WithUnaryClientMetadataInterceptor(requestIDKey),
		zerogrpc.WithStreamClientLogInterceptor(log.Logger),
		zerogrpc.WithStreamClientMetadataInterceptor(requestIDKey),
	)
	if err != nil {
		zLogger.Fatal().Err(err).Msg("start client")
	}
	return conn, api.NewTextServiceClient(conn)
}

func main() {
	zLogger := zerolog.New(zerolog.ConsoleWriter{Out: os.Stdout}).With().Timestamp().Logger().Hook(hook.XRequestIDHook{XRequestIDKey: requestIDKey})
	log.Logger = zLogger
	grpclog.SetLoggerV2(zerogrpc.Wrap(zLogger, zerogrpc.WithCallerSkip(3)))
	conn, client := createClient(zLogger)
	defer func() {
		if err := conn.Close(); err != nil {
			zLogger.Error().Err(err).Msg("close client")
		}
	}()
	ctx := context.WithValue(context.Background(), requestIDKey, strconv.FormatInt(time.Now().UnixMilli(), 10))
	message := &api.TextMessage{
		Content: "Hello World",
	}
	result, err := client.TestUnary(ctx, message)
	if err != nil {
		panic(err)
	}
	if result.Content != message.Content {
		panic("Unexpected result")
	}
	req := &api.TextMessage{
		Content: "Message",
	}
	stream, err := client.TestStream(ctx)
	if err != nil {
		panic(err)
	}
	for range 10 {
		if err := stream.Send(req); err != nil {
			panic(err)
		}
	}
	if err := stream.CloseSend(); err != nil {
		panic(err)
	}
	for {
		result, err := stream.Recv()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			panic(err)
		}
		log.Info().Msg(result.Content)
	}
}
