package node_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/berquerant/ndql/pkg/node"
	"github.com/berquerant/ndql/pkg/util"
	"github.com/stretchr/testify/assert"
)

type compareCase struct {
	left, right node.Data
	want        node.CompareResult
}

func runCompareCases(t *testing.T, cases []compareCase) {
	t.Helper()
	for _, tc := range cases {
		title := fmt.Sprintf("%s_%s", tc.left.Display(), tc.right.Display())
		t.Run(title, func(t *testing.T) {
			got := tc.left.AsOp().Compare(tc.right.AsOp())
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestComparePrimitives(t *testing.T) {
	runCompareCases(t, []compareCase{
		{left: node.NewNull(), right: node.NewNull(), want: node.CmpEqual},
		{left: node.NewNull(), right: node.Bool(false), want: node.CmpUnknown},
		{left: node.Bool(false), right: node.Bool(true), want: node.CmpLess},
		{left: node.Bool(true), right: node.Bool(false), want: node.CmpGreater},
		{left: node.Bool(true), right: node.Bool(true), want: node.CmpEqual},
		{left: node.Float(2), right: node.Bool(false), want: node.CmpUnknown},
		{left: node.Float(2), right: node.Float(3), want: node.CmpLess},
		{left: node.Float(3), right: node.Float(3), want: node.CmpEqual},
		{left: node.Float(2), right: node.Float(1), want: node.CmpGreater},
		{left: node.Int(2), right: node.Float(3), want: node.CmpLess},
		{left: node.Float(3), right: node.Int(2), want: node.CmpGreater},
		{left: node.Int(3), right: node.Int(4), want: node.CmpLess},
		{left: node.Int(4), right: node.Int(4), want: node.CmpEqual},
		{left: node.Int(5), right: node.Int(4), want: node.CmpGreater},
		{left: node.Int(3), right: node.String(""), want: node.CmpUnknown},
		{left: node.String("a"), right: node.String("b"), want: node.CmpLess},
		{left: node.String("b"), right: node.String("b"), want: node.CmpEqual},
		{left: node.String("c"), right: node.String("b"), want: node.CmpGreater},
	})
}

func TestCompareTemporal(t *testing.T) {
	t10 := node.Time(util.Must(time.Parse(time.DateTime, "2026-01-02 10:00:00")))
	t11 := node.Time(util.Must(time.Parse(time.DateTime, "2026-01-02 11:00:00")))
	t12 := node.Time(util.Must(time.Parse(time.DateTime, "2026-01-02 12:00:00")))
	runCompareCases(t, []compareCase{
		{left: node.String("a"), right: t10, want: node.CmpUnknown},
		{left: t10, right: t11, want: node.CmpLess},
		{left: t11, right: t11, want: node.CmpEqual},
		{left: t12, right: t11, want: node.CmpGreater},
		{left: t10, right: node.Duration(time.Minute), want: node.CmpUnknown},
		{left: node.Duration(time.Minute), right: node.Duration(time.Minute * 2), want: node.CmpLess},
		{left: node.Duration(time.Minute), right: node.Duration(time.Minute), want: node.CmpEqual},
		{left: node.Duration(time.Minute * 3), right: node.Duration(time.Minute * 2), want: node.CmpGreater},
	})
}
