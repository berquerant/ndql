package run

import (
	"context"
	"fmt"
	"sync"

	"github.com/berquerant/ndql/pkg/capabilities"
	"github.com/berquerant/ndql/pkg/node"
)

type outputBudget struct {
	mu       sync.Mutex
	maxRows  int
	maxBytes int64
	rows     int
	bytes    int64
}

func newOutputBudget(limits capabilities.LimitPolicy) *outputBudget {
	return &outputBudget{
		maxRows:  limits.MaxOutputRows,
		maxBytes: limits.MaxOutputBytes,
	}
}

func (b *outputBudget) write(writeFn func(*node.Node) (int, error), n *node.Node) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.maxRows > 0 && b.rows >= b.maxRows {
		return fmt.Errorf("%w: output rows exceeded max_rows %d", capabilities.ErrLimitExceeded, b.maxRows)
	}
	written, err := writeFn(n)
	if err != nil {
		return err
	}
	b.rows++
	b.bytes += int64(written)
	if b.maxBytes > 0 && b.bytes > b.maxBytes {
		return fmt.Errorf("%w: output bytes exceeded max_output_bytes %d", capabilities.ErrLimitExceeded, b.maxBytes)
	}
	return nil
}

func (r *runner) list(ctx context.Context) error {
	if err := r.SetupSources(); err != nil {
		return err
	}
	policy, err := r.Policy()
	if err != nil {
		return err
	}
	if policy.Limits.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, policy.Limits.Timeout)
		defer cancel()
	}

	it, err := r.Sources.ReadInput()
	if err != nil {
		return err
	}
	budget := newOutputBudget(policy.Limits)
	for n := range it {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := budget.write(r.WriteNodeBytes, n); err != nil {
			return err
		}
	}
	return nil
}
