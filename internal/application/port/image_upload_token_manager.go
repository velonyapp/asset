package port

import (
	"context"
	"errors"

	"github.com/velonyapp/asset/internal/domain/vo"
)

var ErrImageUploadTokenInvalid = errors.New("image upload token invalid")

type ImageUploadTokenManager interface {
	Generate(ctx context.Context, imageID vo.ImageID) (string, error)
	Verify(ctx context.Context, token string, imageID vo.ImageID) error
}
