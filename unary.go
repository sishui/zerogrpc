package zerogrpc

import (
	"context"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// UnaryOutgoingInterceptor is a client interceptor that adds metadata to the outgoing request.
func UnaryOutgoingInterceptor(key ContextKey) grpc.UnaryClientInterceptor {
	lowerKey := strings.ToLower(string(key))
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker, opts ...grpc.CallOption,
	) error {
		if value, ok := ctx.Value(key).(string); ok && value != "" {
			ctx = metadata.AppendToOutgoingContext(ctx, lowerKey, value)
		}
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

// WithUnaryClientMetadataInterceptor returns a DialOption that chains UnaryOutgoingInterceptor.
func WithUnaryClientMetadataInterceptor(key ContextKey) grpc.DialOption {
	return grpc.WithChainUnaryInterceptor(UnaryOutgoingInterceptor(key))
}

// UnaryIncomingInterceptor is a server interceptor that extracts metadata from the incoming request.
func UnaryIncomingInterceptor(key ContextKey) grpc.UnaryServerInterceptor {
	lowerKey := strings.ToLower(string(key))
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return handler(ctx, req)
		}
		if values := md.Get(lowerKey); len(values) > 0 {
			ctx = context.WithValue(ctx, key, values[0])
		}
		return handler(ctx, req)
	}
}

// WithUnaryServerMetadataInterceptor returns a ServerOption that chains UnaryIncomingInterceptor.
func WithUnaryServerMetadataInterceptor(key ContextKey) grpc.ServerOption {
	return grpc.ChainUnaryInterceptor(UnaryIncomingInterceptor(key))
}
