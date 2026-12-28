package errors

import (
	stderrors "errors"
	"fmt"
	"testing"
)

func TestNewAndError(t *testing.T) {
	err := New(CodeNotFound, "user not found")
	if err.Code != CodeNotFound {
		t.Fatalf("code = %q, want %q", err.Code, CodeNotFound)
	}
	if got, want := err.Error(), "user not found"; got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
	if err.Unwrap() != nil {
		t.Fatal("Unwrap() should be nil")
	}

	empty := New(CodeInternal, "")
	if got, want := empty.Error(), string(CodeInternal); got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
}

func TestNewf(t *testing.T) {
	err := Newf(CodeInvalidInput, "port %d out of range", 70000)
	if got, want := err.Error(), "port 70000 out of range"; got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
}

func TestWrap(t *testing.T) {
	cause := stderrors.New("connection refused")
	err := Wrap(CodePeerOffline, "send message", cause)
	if got, want := err.Error(), "send message: connection refused"; got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
	if !stderrors.Is(err, cause) {
		t.Fatal("errors.Is should find the wrapped cause")
	}
	if !Is(err, CodePeerOffline) {
		t.Fatal("Is should match wrapped code")
	}
}

func TestWrapf(t *testing.T) {
	cause := stderrors.New("disk full")
	err := Wrapf(CodeIO, "save %s", cause, "avatar.png")
	if got, want := err.Error(), "save avatar.png: disk full"; got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
}

func TestCodeOf(t *testing.T) {
	if got := CodeOf(nil); got != "" {
		t.Fatalf("CodeOf(nil) = %q, want empty", got)
	}
	if got := CodeOf(stderrors.New("boom")); got != CodeInternal {
		t.Fatalf("CodeOf(generic) = %q, want %q", got, CodeInternal)
	}

	base := New(CodeTimeout, "dial timed out")
	wrapped := fmt.Errorf("connect: %w", base)
	if got := CodeOf(wrapped); got != CodeTimeout {
		t.Fatalf("CodeOf(wrapped) = %q, want %q", got, CodeTimeout)
	}
	if !Is(wrapped, CodeTimeout) {
		t.Fatal("Is should match an AppError in the chain")
	}
	if Is(wrapped, CodeNotFound) {
		t.Fatal("Is should not match a different code")
	}
	if Is(nil, CodeNotFound) {
		t.Fatal("Is(nil) should be false")
	}
}
