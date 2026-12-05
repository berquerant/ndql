package run

import (
	"context"
	"fmt"
	"math"

	"github.com/berquerant/ndql/pkg/iterx"
	"github.com/berquerant/ndql/pkg/parse"
	"github.com/berquerant/ndql/pkg/tree"
	"golang.org/x/sync/errgroup"
)

func effectiveConcurrency(requested uint, maxConcurrency int) int {
	concurrency := 1
	if requested > 0 {
		if requested > uint(math.MaxInt) {
			concurrency = math.MaxInt
		} else {
			concurrency = int(requested)
		}
	}
	if maxConcurrency > 0 && concurrency > maxConcurrency {
		return maxConcurrency
	}
	return concurrency
}

func (r *runner) query(ctx context.Context) error {
	if err := r.SetupSources(); err != nil {
		return err
	}
	if err := r.SetupQuery(); err != nil {
		return err
	}
	p, err := parse.NewSQLParser().Parse(r.Query)
	if err != nil {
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
	cit := iterx.NewClonableIter(it)
	defer cit.Close()

	var (
		eg, eCtx = errgroup.WithContext(ctx)
		recvCs   = make([]chan *tree.N, len(p.Nodes))
		budget   = newOutputBudget(policy.Limits)
	)
	for i := range p.Nodes {
		recvC := make(chan *tree.N, 100)
		recvCs[i] = recvC
		eg.Go(func() error {
			for n := range recvC {
				if err := budget.write(r.MarshalNode, r.WriteBytes, n); err != nil {
					return err
				}
			}
			return nil
		})
	}

	concurrency := effectiveConcurrency(r.Concurrency, policy.Limits.MaxConcurrency)
	treeOpts := []tree.Option{
		tree.WithPolicy(policy),
		tree.WithContentCache(r.Sources.ContentCache()),
	}
	for i, n := range p.Nodes {
		vit := cit.Clone()
		eg.Go(func() error {
			if err := tree.AsChan(eCtx, vit.Values(), n, concurrency, recvCs[i], treeOpts...); err != nil {
				return fmt.Errorf("%w: node[%d]", err, i)
			}
			return nil
		})
	}

	return eg.Wait()
}
