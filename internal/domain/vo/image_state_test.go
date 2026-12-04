package vo

import (
	"errors"
	"testing"
)

func TestNewImageState(t *testing.T) {
	tests := []struct {
		name     string
		value    string
		expected ImageState
	}{
		{
			name:     "awaiting upload",
			value:    "AWAITING_UPLOAD",
			expected: ImageStateAwaitingUpload,
		},
		{
			name:     "pending",
			value:    "PENDING",
			expected: ImageStatePending,
		},
		{
			name:     "active",
			value:    "ACTIVE",
			expected: ImageStateActive,
		},
		{
			name:     "deleted",
			value:    "DELETED",
			expected: ImageStateDeleted,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state, err := NewImageState(tt.value)
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}

			if !state.Equal(tt.expected) {
				t.Errorf("expected %s, got %s", tt.expected, state)
			}
		})
	}
}

func TestNewImageState_WhenInvalid(t *testing.T) {
	for _, value := range []string{"INVALID", "PROCESSING"} {
		t.Run(value, func(t *testing.T) {
			state, err := NewImageState(value)

			if !errors.Is(err, ErrImageStateInvalid) {
				t.Fatalf("expected ErrImageStateInvalid, got %v", err)
			}

			if state != "" {
				t.Errorf("expected empty state, got %s", state)
			}
		})
	}
}

func TestImageState_String(t *testing.T) {
	state := ImageStateAwaitingUpload

	if state.String() != "AWAITING_UPLOAD" {
		t.Errorf("expected AWAITING_UPLOAD, got %s", state.String())
	}
}

func TestImageState_Equal(t *testing.T) {
	if !ImageStateActive.Equal(ImageStateActive) {
		t.Error("expected states to be equal")
	}

	if ImageStateActive.Equal(ImageStateAwaitingUpload) {
		t.Error("expected states to be different")
	}
}
