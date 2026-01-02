package internal

import (
	"context"
	"fmt"
	"log/slog"

	http3testv1 "github.com/jsazanami-del/connectrpc-over-quic/pkg/gen/http3test/v1"
	"github.com/jsazanami-del/connectrpc-over-quic/pkg/gen/http3test/v1/http3testv1connect"
)

var _ http3testv1connect.TestServiceHandler = (*testService)(nil)

type testService struct {
	http3testv1connect.UnimplementedTestServiceHandler
}

func NewTestService() http3testv1connect.TestServiceHandler {
	return &testService{}
}

func (t *testService) TestApi(ctx context.Context, req *http3testv1.TestApiRequest) (*http3testv1.TestApiResponse, error) {
	slog.Info("TestApi", "name", req.GetName())
	return &http3testv1.TestApiResponse{
		Message: fmt.Sprintf("Hello, %s!", req.GetName()),
	}, nil
}
