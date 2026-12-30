package review

import (
	"context"
	"errors"
	"github.com/rejisterjack/scrute/internal/gitdiff"
	"testing"
)

type cancelledProvider struct {
	cancel context.CancelFunc
	calls  int
}

func (p *cancelledProvider) Complete(context.Context, string, string, string) (string, int, int, error) {
	p.calls++
	p.cancel()
	return "incomplete", 0, 0, nil
}

func TestDoNotRetryCancelledReview(t *testing.T) {
	for _, before := range []bool{true, false} {
		ctx, cancel := context.WithCancel(t.Context())
		p := &cancelledProvider{cancel: cancel}
		expected := 1
		if before {
			cancel()
			expected = 0
		}
		_, err := (Runner{Model: p, MaxDiffBytes: 4096}).Run(ctx, []gitdiff.FileChange{{Path: "例.go", Text: "changed"}})
		cancel()
		if !errors.Is(err, context.Canceled) || p.calls != expected {
			t.Errorf("before=%v: calls %d, error %v", before, p.calls, err)
		}
	}
}
func BenchmarkValidateReview(b *testing.B) {
	chunk := []Section{{Path: "例.go", Lines: 100}}
	for b.Loop() {
		_, err := parseChunk(`{"summary":"review","issues":[{"file":"例.go","line":99,"title":"Check","detail":"inspect","severity":"warning"}]}`, chunk)
		if err != nil {
			b.Fatal(err)
		}
	}
}
