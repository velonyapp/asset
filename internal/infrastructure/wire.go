package infrastructure

import (
	"github.com/velonyapp/asset/internal/infrastructure/data/mysql"
	"github.com/velonyapp/asset/internal/infrastructure/data/s3"
	"github.com/velonyapp/asset/internal/infrastructure/image"
	"github.com/velonyapp/asset/internal/infrastructure/messaging/protobuf"

	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	image.NewUploadTokenManager,
	image.NewProcessor,
	mysql.NewConnection,
	mysql.NewUnitOfWork,
	mysql.NewImageRepo,
	mysql.NewImageQuery,
	mysql.NewEventPublisher,
	s3.NewClient,
	s3.NewStorage,
	protobuf.NewEventEncoder,
)
