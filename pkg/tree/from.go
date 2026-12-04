package tree

import (
	"github.com/berquerant/ndql/pkg/iterx"
	"github.com/berquerant/ndql/pkg/node"
	. "github.com/berquerant/ndql/pkg/parse"
)

// FROM (SELECT ...) [AS ...]
func (v TreeVisitor) VisitFromClause(n *FromClause) (NFunction, error) {
	if n.Subquery == nil {
		return nil, v.notImplemented(n, "empty FromClause")
	}
	f, err := v.VisitSelectStmt(n.Subquery)
	if err != nil {
		return nil, v.newErr(err, n, "FromClause")
	}
	if n.Alias != "" {
		tableName := n.Alias
		return iterx.CombineFunction(f, iterx.NewMapFunction(MapNodeDataFunction(
			"ReplaceNodeTable",
			func(k string, v ND) (string, ND, error) {
				key := KeyFromString(k)
				if key.Table == "" && node.IsBuiltinKey(key.Column) {
					return k, v, nil
				}
				key.Table = tableName
				return key.String(), v, nil
			},
		)))
	}
	return f, nil
}
