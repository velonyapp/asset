package entity

import (
	"errors"
	"time"

	"github.com/velonyapp/asset/internal/domain/event"
	"github.com/velonyapp/asset/internal/domain/vo"
)

var (
	ErrImageDeleted           = errors.New("image is deleted")
	ErrImageNotAwaitingUpload = errors.New("image is not awaiting upload")
	ErrImageAlreadyDeleted    = errors.New("image is already deleted")
	ErrImageAlreadyPending    = errors.New("image is already pending")
	ErrImageNotPending        = errors.New("image is not pending")
	ErrImageActive            = errors.New("image is active")
	ErrImageAlreadyActive     = errors.New("image is already active")
)

type Image struct {
	id         vo.ImageID
	tags       vo.Tags
	metadata   vo.Metadata
	objectKey  vo.ObjectKey
	state      vo.ImageState
	width      vo.ImageWidth
	height     vo.ImageHeight
	format     vo.ImageFormat
	createTime time.Time
	updateTime time.Time

	domainEvents []event.DomainEvent

	version uint32
	isNew   bool
	isDirty bool
}

func NewImage(
	tags vo.Tags,
	metadata vo.Metadata,
	objectKey vo.ObjectKey,
	width vo.ImageWidth,
	height vo.ImageHeight,
	format vo.ImageFormat,
	now time.Time,
) *Image {
	id := vo.GenerateImageID()
	state := vo.ImageStateAwaitingUpload

	a := &Image{
		id:         id,
		tags:       tags,
		metadata:   metadata,
		objectKey:  objectKey,
		state:      state,
		width:      width,
		height:     height,
		format:     format,
		createTime: now,
		updateTime: now,

		version: 0,
		isNew:   true,
		isDirty: true,
	}

	a.recordEvent(event.NewImageCreated(id, tags, metadata, objectKey, now))

	return a
}

func ReconstituteImage(
	id vo.ImageID,
	tags vo.Tags,
	metadata vo.Metadata,
	objectKey vo.ObjectKey,
	state vo.ImageState,
	width vo.ImageWidth,
	height vo.ImageHeight,
	format vo.ImageFormat,
	createTime time.Time,
	updateTime time.Time,
	version uint32,
) *Image {
	return &Image{
		id:         id,
		tags:       tags,
		metadata:   metadata,
		objectKey:  objectKey,
		state:      state,
		width:      width,
		height:     height,
		format:     format,
		createTime: createTime,
		updateTime: updateTime,
		version:    version,
	}
}

func (a *Image) ID() vo.ImageID {
	return a.id
}

func (a *Image) Tags() vo.Tags {
	return a.tags
}

func (a *Image) Metadata() vo.Metadata {
	return a.metadata
}

func (a *Image) ObjectKey() vo.ObjectKey {
	return a.objectKey
}

func (a *Image) State() vo.ImageState {
	return a.state
}

func (a *Image) Width() vo.ImageWidth {
	return a.width
}

func (a *Image) Height() vo.ImageHeight {
	return a.height
}

func (a *Image) Format() vo.ImageFormat {
	return a.format
}

func (a *Image) CreateTime() time.Time {
	return a.createTime
}

func (a *Image) UpdateTime() time.Time {
	return a.updateTime
}

func (a *Image) IsAwaitingUpload() bool {
	return a.state.Equal(vo.ImageStateAwaitingUpload)
}

func (a *Image) IsPending() bool {
	return a.state.Equal(vo.ImageStatePending)
}

func (a *Image) IsActive() bool {
	return a.state.Equal(vo.ImageStateActive)
}

func (a *Image) IsDeleted() bool {
	return a.state.Equal(vo.ImageStateDeleted)
}

func (a *Image) CanStartUpload() error {
	if a.IsDeleted() {
		return ErrImageDeleted
	}
	if a.IsActive() {
		return ErrImageActive
	}
	if a.IsPending() {
		return ErrImageAlreadyPending
	}
	if !a.IsAwaitingUpload() {
		return ErrImageNotAwaitingUpload
	}

	return nil
}

func (a *Image) CanCancelUpload() error {
	if a.IsDeleted() {
		return ErrImageDeleted
	}
	if !a.IsPending() {
		return ErrImageNotPending
	}

	return nil
}

func (a *Image) CanCompleteUpload() error {
	if a.IsDeleted() {
		return ErrImageDeleted
	}
	if a.IsActive() {
		return ErrImageAlreadyActive
	}
	if !a.IsPending() {
		return ErrImageNotPending
	}

	return nil
}

func (a *Image) CanDelete() error {
	if a.IsDeleted() {
		return ErrImageAlreadyDeleted
	}

	return nil
}

func (a *Image) StartUpload(now time.Time) error {
	if err := a.CanStartUpload(); err != nil {
		return err
	}

	newState := vo.ImageStatePending

	a.state = newState
	a.updateTime = now

	a.markDirty()

	return nil
}

func (a *Image) CancelUpload(now time.Time) error {
	if err := a.CanCancelUpload(); err != nil {
		return err
	}

	newState := vo.ImageStateAwaitingUpload

	a.state = newState
	a.updateTime = now

	a.markDirty()

	return nil
}

func (a *Image) CompleteUpload(now time.Time) error {
	if err := a.CanCompleteUpload(); err != nil {
		return err
	}

	newState := vo.ImageStateActive

	a.state = newState
	a.updateTime = now

	a.markDirty()

	a.recordEvent(event.NewImageActive(a.id, a.tags, a.metadata, now))

	return nil
}

func (a *Image) Delete(now time.Time) error {
	if err := a.CanDelete(); err != nil {
		return err
	}

	newState := vo.ImageStateDeleted

	a.state = newState
	a.updateTime = now

	a.markDirty()

	a.recordEvent(event.NewImageDeleted(a.id, a.tags, a.metadata, now))

	return nil
}

func (a *Image) PullEvents() []event.DomainEvent {
	pulled := a.domainEvents
	a.domainEvents = nil
	return pulled
}

func (a *Image) recordEvent(domainEvent event.DomainEvent) {
	a.domainEvents = append(a.domainEvents, domainEvent)
}

func (a *Image) Version() uint32 {
	return a.version
}

func (a *Image) IsNew() bool {
	return a.isNew
}

func (a *Image) IsDirty() bool {
	return a.isDirty
}

func (a *Image) markDirty() {
	if a.isDirty {
		return
	}

	a.isDirty = true
	a.version++
}

func (a *Image) MarkPersisted() {
	a.isNew = false
	a.isDirty = false
}
