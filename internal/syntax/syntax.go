package syntax

import (
	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_go "github.com/tree-sitter/tree-sitter-go/bindings/go"
)

type Parser struct {
	tree *tree_sitter.Tree
}

func NewParser(bufferContents []byte, filetype string) *Parser {
	goLanguage := tree_sitter.NewLanguage(tree_sitter_go.Language())

	parser := tree_sitter.NewParser()
	defer parser.Close()
	parser.SetLanguage(goLanguage)

	tree := parser.Parse(bufferContents, nil)

	return &Parser{
		tree: tree,
	}
}

// Close and cleanup the CGO pieces of the parser
func (p *Parser) Close() {
	p.tree.Close()
}
