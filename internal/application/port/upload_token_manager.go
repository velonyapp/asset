package port

import (
	"context"
	"errors"

	"github.com/velonyapp/asset/internal/domain/vo"
)

var ErrUploadTokenInvalid = errors.New("upload token invalid")

type UploadTokenManager interface {
	Generate(ctx context.Context, imageID vo.ImageID) (string, error)
	Verify(ctx context.Context, token string, imageID vo.ImageID) error
}
