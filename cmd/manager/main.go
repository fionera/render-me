package main

import (
	"context"
	"io"
	"log"
	"net/http"
	"os"

	connect "connectrpc.com/connect"
	"connectrpc.com/grpcreflect"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
	"google.golang.org/grpc/grpclog"

	render_mev1 "github.com/fionera/render-me/gen/proto/render_me/v1"
	"github.com/fionera/render-me/gen/proto/render_me/v1/render_mev1connect"
)

const (
	endpoint        = ""
	accessKeyID     = ""
	secretAccessKey = ""
	useSSL          = true
	bucketName      = "flamenco"
)

func init() {
	grpclog.SetLoggerV2(grpclog.NewLoggerV2(io.Discard, os.Stderr, os.Stderr))
}

type manager struct {
}

func (m *manager) Heartbeat(ctx context.Context, req *connect.Request[render_mev1.HeartbeatRequest]) (*connect.Response[render_mev1.HeartbeatResponse], error) {
	log.Println(req.Msg.MachineId)

	return connect.NewResponse(&render_mev1.HeartbeatResponse{}), nil
}

func main() {
	mux := http.NewServeMux()

	reflector := grpcreflect.NewStaticReflector(
		render_mev1connect.CallbackServiceName,
	)

	m := &manager{}

	mux.Handle(render_mev1connect.NewCallbackServiceHandler(m))
	mux.Handle(grpcreflect.NewHandlerV1(reflector))
	mux.Handle(grpcreflect.NewHandlerV1Alpha(reflector))

	http.ListenAndServe(":8123", h2c.NewHandler(mux, &http2.Server{}))
}
