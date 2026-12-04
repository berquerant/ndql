package parse

import "errors"

// Parser parses a SQL query string into a Result containing statement ASTs.
type Parser interface {
	Parse(s string) (*Result, error)
}

// Node represents a top-level parsed SQL statement.
type Node = StmtNode

// Result holds the parsed statements and any warnings produced during parsing.
type Result struct {
	Nodes []Node
	Warns []error
}

// SQLParser implements Parser using the built-in hand-written SQL parser.
type SQLParser struct{}

// NewSQLParser returns a new SQLParser instance.
func NewSQLParser() *SQLParser {
	return &SQLParser{}
}

var _ Parser = &SQLParser{}

// ErrParse is wrapped by all lexical and syntax errors returned by the SQL parser.
var ErrParse = errors.New("ParseError")

// Parse parses s into a Result containing the parsed SQL statement AST nodes.
func (*SQLParser) Parse(s string) (*Result, error) {
	nodes, err := ParseSQL(s)
	if err != nil {
		return nil, err
	}
	return &Result{
		Nodes: nodes,
	}, nil
}
