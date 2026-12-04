package parse_test

import (
	"bytes"
	"testing"

	"github.com/berquerant/ndql/pkg/parse"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSQLParserAndDump(t *testing.T) {
	p := parse.NewSQLParser()
	res, err := p.Parse("select k1 as a from (select *) as t1 where k1 > 0")
	require.NoError(t, err)
	require.Len(t, res.Nodes, 1)

	t.Run("DumpModeText", func(t *testing.T) {
		var buf bytes.Buffer
		parse.Dump(&buf, res.Nodes[0], "|", parse.DumpModeText)
		out := buf.String()
		assert.Contains(t, out, "00000:000::*parse.SelectStmt:")
		assert.Contains(t, out, ":*parse.SelectField:")
		assert.Contains(t, out, ":*parse.FromClause:")
		assert.Contains(t, out, ":*parse.BinaryExpr:")
	})

	t.Run("DumpModeVerbose", func(t *testing.T) {
		var buf bytes.Buffer
		parse.Dump(&buf, res.Nodes[0], "|", parse.DumpModeVerbose)
		out := buf.String()
		assert.Contains(t, out, `"alias":"a"`)
		assert.Contains(t, out, `"op":"\u003e"`)
		assert.Contains(t, out, `"kind":"INT"`)
	})

	t.Run("Dump nil node is a no-op", func(t *testing.T) {
		var buf bytes.Buffer
		parse.Dump(&buf, nil, "|", parse.DumpModeText)
		assert.Empty(t, buf.String())
	})

	t.Run("Parse error wraps ErrParse", func(t *testing.T) {
		_, err := p.Parse("invalid query")
		require.Error(t, err)
		assert.ErrorIs(t, err, parse.ErrParse)
	})
}
