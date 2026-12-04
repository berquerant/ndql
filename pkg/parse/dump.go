package parse

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"strings"

	"github.com/berquerant/ndql/pkg/logx"
)

// DumpMode controls the formatting of AST dump output.
type DumpMode int

const (
	DumpModeUnknown DumpMode = iota
	DumpModeText
	DumpModeVerbose
)

// Dump displays an ASTNode tree as formatted text to w.
func Dump(w io.Writer, n ASTNode, indentString string, mode DumpMode) {
	if n == nil {
		return
	}
	n.Accept(NewTreeDumper(w, indentString, mode))
}

// TreeDumper implements Visitor to render an ASTNode tree line by line.
type TreeDumper struct {
	w            io.Writer
	nodeIndex    int
	indentLevel  int
	indentString string
	mode         DumpMode
}

// NewTreeDumper creates a TreeDumper writing to w with the given indent string and mode.
func NewTreeDumper(w io.Writer, indentString string, mode DumpMode) *TreeDumper {
	return &TreeDumper{
		w:            w,
		indentString: indentString,
		mode:         mode,
	}
}

func (d *TreeDumper) print(n ASTNode) {
	indent := strings.Repeat(d.indentString, d.indentLevel)
	output := fmt.Sprintf("%05d:%03d:%s:%T:",
		d.nodeIndex, d.indentLevel, indent, n,
	)
	switch d.mode {
	case DumpModeText:
		output += fmt.Sprintf("%v", n)
	case DumpModeVerbose:
		b, err := json.Marshal(n)
		if err != nil {
			slog.Error("TreeDumper",
				slog.Int("index", d.nodeIndex),
				slog.Int("indent", d.indentLevel),
				logx.Err(err),
			)
			return
		}
		output += string(b)
	}
	_, _ = fmt.Fprintln(d.w, output)
}

func (d TreeDumper) trace(msg string) {
	logx.Trace(msg, slog.Int("index", d.nodeIndex), slog.Int("indent", d.indentLevel))
}

// Enter prints the current node and increases indentation for its children.
func (d *TreeDumper) Enter(n ASTNode) bool {
	d.trace("Enter")
	d.print(n)
	d.nodeIndex++
	d.indentLevel++
	return false
}

// Leave decreases indentation after visiting a node's children.
func (d *TreeDumper) Leave(_ ASTNode) {
	d.trace("Leave")
	d.indentLevel--
}
