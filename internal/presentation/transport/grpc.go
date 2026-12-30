package transport

import (
	"math"

	v1 "github.com/velonyapp/asset/gen/api/v1"
	"github.com/velonyapp/asset/internal/conf"
	"github.com/velonyapp/asset/internal/presentation/middleware"
	"github.com/velonyapp/asset/internal/presentation/service"

	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	stdgrpc "google.golang.org/grpc"
)

const (
	defaultGRPCMaxRecvMsgSize = 4 * 1024 * 1024
	grpcMaxRecvOverheadBytes  = 64 * 1024
)

func NewGRPCServer(
	c *conf.Transport,
	imageConf *conf.Image,
	service *service.API,
	tracing middleware.Tracing,
	metrics middleware.Metrics,
	errorMapper middleware.ErrorMapper,
	validation middleware.Validation,
) *grpc.Server {
	maxRecvMsgSize := defaultGRPCMaxRecvMsgSize
	if imageConf.MaxSizeBytes > 0 {
		if imageConf.MaxSizeBytes > int64(math.MaxInt)-grpcMaxRecvOverheadBytes {
			maxRecvMsgSize = math.MaxInt
		} else if limit := int(imageConf.MaxSizeBytes) + grpcMaxRecvOverheadBytes; limit > maxRecvMsgSize {
			maxRecvMsgSize = limit
		}
	}

	opts := []grpc.ServerOption{
		grpc.Address(c.Grpc.Address),
		grpc.Options(
			stdgrpc.MaxRecvMsgSize(maxRecvMsgSize),
		),
		grpc.Middleware(
			recovery.Recovery(),
			tracing.Middleware(),
			metrics.Middleware(),
			errorMapper.Middleware(),
			validation.Middleware(),
		),
	}

	if c.Grpc.Timeout != nil {
		opts = append(opts, grpc.Timeout(c.Grpc.Timeout.AsDuration()))
	}

	srv := grpc.NewServer(opts...)

	v1.RegisterAssetServiceServer(srv, service)

	return srv
}
