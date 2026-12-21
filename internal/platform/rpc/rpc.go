package rpc

import (
	"log/slog"

	"connectrpc.com/connect"
)

// HandlerOptions is what every Pulse handler is build with: a request ID,
// a log line per call, and a panic turned into an internal error
func HandlerOptions(log *slog.Logger) connect.HandlerOption {
	return connect.WithHandlerOptions(
		connect.WithInterceptors(requestID(), logging(log)),
		recovered(log)
		)
}
