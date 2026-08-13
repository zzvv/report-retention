package report

import (
	"io"
	"strings"
	"sync"
	"testing"
)

type trackedReadCloser struct {
	io.Reader
	onClose func()
}

func (r *trackedReadCloser) Close() error {
	r.onClose()
	return nil
}

type trackedReader struct {
	mu     sync.Mutex
	opened int
	closed int
}

func (r *trackedReader) Open(_ string) (io.ReadCloser, error) {
	r.mu.Lock()
	r.opened++
	r.mu.Unlock()
	return &trackedReadCloser{Reader: strings.NewReader("daily sales\nbody"), onClose: func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.closed++
	}}, nil
}

func (r *trackedReader) Counts() (int, int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.opened, r.closed
}

func TestArchiveClosesReaderAfterExtractingSummary(t *testing.T) {
	reader := &trackedReader{}
	service := NewService(NewStore(), reader)
	archive, err := service.Archive("archive-1", "/exports/daily.csv")
	if err != nil {
		t.Fatalf("Archive() error = %v", err)
	}
	if archive.Summary != "daily sales" {
		t.Fatalf("summary = %q, want daily sales", archive.Summary)
	}
	opened, closed := reader.Counts()
	if opened != 1 || closed != 1 {
		t.Fatalf("reader opened/closed = %d/%d, want 1/1", opened, closed)
	}
}

func TestArchiveRejectsMissingPath(t *testing.T) {
	service := NewService(NewStore(), &trackedReader{})
	if _, err := service.Archive("archive-2", ""); err == nil {
		t.Fatal("Archive() error = nil, want validation error")
	}
}
