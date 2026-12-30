package middleware

import (
	"context"
	"errors"
	stdhttp "net/http"

	apiv1 "github.com/velonyapp/asset/gen/api/v1"
	applicationcommon "github.com/velonyapp/asset/internal/application/common"
	applicationport "github.com/velonyapp/asset/internal/application/port"
	domainentity "github.com/velonyapp/asset/internal/domain/entity"
	domainrepo "github.com/velonyapp/asset/internal/domain/repo"
	domainvo "github.com/velonyapp/asset/internal/domain/vo"
	presentationservice "github.com/velonyapp/asset/internal/presentation/service"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/go-kratos/kratos/v3/middleware"
)

type ErrorMapper middleware.Middleware

func NewErrorMapper() ErrorMapper {
	return ErrorMapper(
		func(next middleware.Handler) middleware.Handler {
			return func(ctx context.Context, req any) (any, error) {
				reply, err := next(ctx, req)
				if err == nil {
					return reply, nil
				}

				var kratosErr *kerrors.Error
				if errors.As(err, &kratosErr) {
					return reply, err
				}

				switch {
				// Presentation Service
				case errors.Is(err, presentationservice.ErrInvalidImageResourceName):
					return reply, kerrors.BadRequest("",
						presentationservice.ErrInvalidImageResourceName.Error(),
					)
				case errors.Is(err, presentationservice.ErrImageTooLarge):
					return reply, kerrors.New(
						stdhttp.StatusRequestEntityTooLarge,
						"",
						presentationservice.ErrImageTooLarge.Error(),
					)

				// Application Common
				case errors.Is(err, applicationcommon.ErrImageNotFound):
					return reply, kerrors.NotFound(
						apiv1.ErrorReason_IMAGE_NOT_FOUND.String(),
						applicationcommon.ErrImageNotFound.Error(),
					)

				// Application Port
				case errors.Is(err, applicationport.ErrImageUploadTokenInvalid):
					return reply, kerrors.Unauthorized("",
						applicationport.ErrImageUploadTokenInvalid.Error(),
					)

				// Domain Entity
				case errors.Is(err, domainentity.ErrImageDeleted):
					return reply, kerrors.BadRequest("",
						domainentity.ErrImageDeleted.Error(),
					)
				case errors.Is(err, domainentity.ErrImageNotAwaitingUpload):
					return reply, kerrors.BadRequest("",
						domainentity.ErrImageNotAwaitingUpload.Error(),
					)
				case errors.Is(err, domainentity.ErrImageNotPending):
					return reply, kerrors.BadRequest("",
						domainentity.ErrImageNotPending.Error(),
					)

				// Domain Repository
				case errors.Is(err, domainrepo.ErrObjectKeyAlreadyExists):
					return reply, kerrors.Conflict("",
						domainrepo.ErrObjectKeyAlreadyExists.Error(),
					)
				case errors.Is(err, domainrepo.ErrImageVersionConflict):
					return reply, kerrors.Conflict("",
						domainrepo.ErrImageVersionConflict.Error(),
					)

				// Domain Value Object
				case errors.Is(err, domainvo.ErrImageIDInvalid):
					return reply, kerrors.BadRequest("",
						domainvo.ErrImageIDInvalid.Error(),
					)
				case errors.Is(err, domainvo.ErrImageStateInvalid):
					return reply, kerrors.BadRequest("",
						domainvo.ErrImageStateInvalid.Error(),
					)
				case errors.Is(err, domainvo.ErrObjectKeyEmpty):
					return reply, kerrors.BadRequest("",
						domainvo.ErrObjectKeyEmpty.Error(),
					)
				case errors.Is(err, domainvo.ErrObjectKeyElementEmpty):
					return reply, kerrors.BadRequest("",
						domainvo.ErrObjectKeyElementEmpty.Error(),
					)
				case errors.Is(err, domainvo.ErrObjectKeyTooLong):
					return reply, kerrors.BadRequest("",
						domainvo.ErrObjectKeyTooLong.Error(),
					)
				case errors.Is(err, domainvo.ErrObjectKeyInvalidCharacter):
					return reply, kerrors.BadRequest("",
						domainvo.ErrObjectKeyInvalidCharacter.Error(),
					)
				case errors.Is(err, domainvo.ErrTagEmpty):
					return reply, kerrors.BadRequest("",
						domainvo.ErrTagEmpty.Error(),
					)
				case errors.Is(err, domainvo.ErrTagTooLong):
					return reply, kerrors.BadRequest("",
						domainvo.ErrTagTooLong.Error(),
					)
				case errors.Is(err, domainvo.ErrTagInvalidCharacter):
					return reply, kerrors.BadRequest("",
						domainvo.ErrTagInvalidCharacter.Error(),
					)
				case errors.Is(err, domainvo.ErrMetadataKeyEmpty):
					return reply, kerrors.BadRequest("",
						domainvo.ErrMetadataKeyEmpty.Error(),
					)
				case errors.Is(err, domainvo.ErrImageWidthNotPositive):
					return reply, kerrors.BadRequest("",
						domainvo.ErrImageWidthNotPositive.Error(),
					)
				case errors.Is(err, domainvo.ErrImageHeightNotPositive):
					return reply, kerrors.BadRequest("",
						domainvo.ErrImageHeightNotPositive.Error(),
					)
				case errors.Is(err, domainvo.ErrImageFormatInvalid):
					return reply, kerrors.BadRequest("",
						domainvo.ErrImageFormatInvalid.Error(),
					)

				default:
					return reply, kerrors.InternalServer("",
						"internal server error",
					).WithCause(err)
				}
			}
		},
	)
}

func (m ErrorMapper) Middleware() middleware.Middleware {
	return middleware.Middleware(m)
}
