package gona

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestIsV3NotFoundUnwrapsWrappedErrors(t *testing.T) {
	err := fmt.Errorf("get VPC %d: %w", 1, &V3NotFoundError{StatusCode: 404})
	if !IsV3NotFound(err) {
		t.Fatal("expected wrapped V3NotFoundError to be recognized")
	}

	if IsV3NotFound(errors.New("some other error")) {
		t.Fatal("expected unrelated error not to be recognized")
	}
}

func TestNewV3ClientTimeout(t *testing.T) {
	if got := NewV3Client("k", "").httpClient.Timeout; got != 300*time.Second {
		t.Fatalf("timeout = %v, want 300s", got)
	}
}
