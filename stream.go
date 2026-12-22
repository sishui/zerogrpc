package zerogrpc

import (
	"context"
	"strings"

	grpcmiddleware "github.com/grpc-ecosystem/go-grpc-middleware/v2"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// StreamOutgoingInterceptor is a client interceptor that adds metadata to the outgoing stream request.
func StreamOutgoingInterceptor(key ContextKey) grpc.StreamClientInterceptor {
	lowerKey := strings.ToLower(string(key))
	return func(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string,
		streamer grpc.Streamer, opts ...grpc.CallOption,
	) (grpc.ClientStream, error) {
		if value, ok := ctx.Value(key).(string); ok && value != "" {
			ctx = metadata.AppendToOutgoingContext(ctx, lowerKey, value)
		}
		return streamer(ctx, desc, cc, method, opts...)
	}
}

// WithStreamClientMetadataInterceptor returns a DialOption that chains StreamOutgoingInterceptor.
func WithStreamClientMetadataInterceptor(key ContextKey) grpc.DialOption {
	return grpc.WithChainStreamInterceptor(StreamOutgoingInterceptor(key))
}

// StreamIncomingInterceptor is a server interceptor that extracts metadata from the incoming stream request.
func StreamIncomingInterceptor(key ContextKey) grpc.StreamServerInterceptor {
	lowerKey := strings.ToLower(string(key))
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		md, ok := metadata.FromIncomingContext(ss.Context())
		if !ok {
			return handler(srv, ss)
		}
		values := md.Get(lowerKey)
		if len(values) == 0 {
			return handler(srv, ss)
		}
		ctx := context.WithValue(ss.Context(), key, values[0])
		wrapped := grpcmiddleware.WrapServerStream(ss)
		wrapped.WrappedContext = ctx
		return handler(srv, wrapped)
	}
}

// WithStreamServerMetadataInterceptor returns a ServerOption that chains StreamIncomingInterceptor.
func WithStreamServerMetadataInterceptor(key ContextKey) grpc.ServerOption {
	return grpc.ChainStreamInterceptor(StreamIncomingInterceptor(key))
}
