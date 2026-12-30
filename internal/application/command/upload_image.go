package command

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/velonyapp/asset/internal/application/common"
	"github.com/velonyapp/asset/internal/application/port"
	"github.com/velonyapp/asset/internal/domain/entity"
	"github.com/velonyapp/asset/internal/domain/repo"
	"github.com/velonyapp/asset/internal/domain/vo"
)

type UploadImage struct {
	ImageID string
	Token   string
	Body    io.Reader
}

type UploadImageResult struct {
	Image       common.ImageResult
	DownloadURL string
}

func (UploadImage) resultType() UploadImageResult {
	return UploadImageResult{}
}

type UploadImageHandler Handler[UploadImage, UploadImageResult]

type uploadImageHandler struct {
	imageRepo          repo.Image
	unitOfWork         port.UnitOfWork
	storage            port.Storage
	imageProcessor     port.ImageProcessor
	uploadTokenManager port.ImageUploadTokenManager
}

func NewUploadImageHandler(
	imageRepo repo.Image,
	unitOfWork port.UnitOfWork,
	storage port.Storage,
	imageProcessor port.ImageProcessor,
	uploadTokenManager port.ImageUploadTokenManager,
) UploadImageHandler {
	return &uploadImageHandler{
		imageRepo:          imageRepo,
		unitOfWork:         unitOfWork,
		storage:            storage,
		imageProcessor:     imageProcessor,
		uploadTokenManager: uploadTokenManager,
	}
}

func (h *uploadImageHandler) Handle(
	ctx context.Context,
	cmd UploadImage,
) (UploadImageResult, error) {
	imageID, _ := vo.NewImageID(cmd.ImageID)

	if err := h.uploadTokenManager.Verify(ctx, cmd.Token, imageID); err != nil {
		return UploadImageResult{}, err
	}

	image, err := h.imageRepo.FindByID(ctx, imageID)
	if err != nil {
		return UploadImageResult{}, err
	}
	if image == nil {
		return UploadImageResult{}, common.ErrImageNotFound
	}

	now := time.Now().UTC()

	if err := image.StartUpload(now); err != nil {
		if errors.Is(err, entity.ErrImageAlreadyPending) ||
			errors.Is(err, entity.ErrImageActive) {
			var downloadURL string

			if errors.Is(err, entity.ErrImageActive) {
				downloadURL, err = h.storage.PresignGet(ctx,
					image.ObjectKey(),
					common.PresignTTL,
				)
				if err != nil {
					return UploadImageResult{}, err
				}
			}

			return UploadImageResult{
				Image: common.ImageResult{
					ID:         image.ID().String(),
					Tags:       image.Tags().Strings(),
					Metadata:   image.Metadata().Map(),
					ObjectKey:  image.ObjectKey().String(),
					State:      image.State().String(),
					Width:      image.Width().Int32(),
					Height:     image.Height().Int32(),
					Format:     image.Format().String(),
					CreateTime: image.CreateTime(),
				},
				DownloadURL: downloadURL,
			}, nil
		}

		return UploadImageResult{}, err
	}

	if err := h.unitOfWork.Do(ctx, func(ctx context.Context) error {
		return h.imageRepo.Save(ctx, image)
	}); err != nil {
		return UploadImageResult{}, err
	}

	var downloadURL string

	if err := func() error {
		pr, pw := io.Pipe()

		processErrChan := make(chan error, 1)

		go func() {
			err := h.imageProcessor.Process(ctx, cmd.Body, pw, image.Width(), image.Height(), image.Format())
			_ = pw.CloseWithError(err)
			processErrChan <- err
		}()

		putErr := h.storage.Put(ctx, image.ObjectKey(), pr)
		if putErr != nil {
			_ = pr.CloseWithError(putErr)
		} else {
			_ = pr.Close()
		}

		processErr := <-processErrChan
		if processErr != nil {
			return processErr
		}
		if putErr != nil {
			return putErr
		}

		now := time.Now().UTC()

		if err := image.CompleteUpload(now); err != nil {
			return err
		}

		downloadURL, err = h.storage.PresignGet(ctx,
			image.ObjectKey(),
			common.PresignTTL,
		)
		if err != nil {
			return err
		}

		return h.unitOfWork.Do(ctx, func(ctx context.Context) error {
			return h.imageRepo.Save(ctx, image)
		})
	}(); err != nil {
		// Try rolling back, failed rollback will be handled by background worker
		h.tryRollback(ctx, imageID)

		return UploadImageResult{}, err
	}

	return UploadImageResult{
		Image: common.ImageResult{
			ID:         image.ID().String(),
			Tags:       image.Tags().Strings(),
			Metadata:   image.Metadata().Map(),
			ObjectKey:  image.ObjectKey().String(),
			State:      image.State().String(),
			Width:      image.Width().Int32(),
			Height:     image.Height().Int32(),
			Format:     image.Format().String(),
			CreateTime: image.CreateTime(),
		},
		DownloadURL: downloadURL,
	}, nil
}

func (h *uploadImageHandler) tryRollback(ctx context.Context, imageID vo.ImageID) error {
	rollbackCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()

	image, err := h.imageRepo.FindByID(rollbackCtx, imageID)
	if err != nil {
		return err
	}
	if image == nil {
		return common.ErrImageNotFound
	}

	now := time.Now().UTC()

	if err := image.CancelUpload(now); err != nil {
		return err
	}

	return h.unitOfWork.Do(rollbackCtx, func(ctx context.Context) error {
		return h.imageRepo.Save(ctx, image)
	})
}
