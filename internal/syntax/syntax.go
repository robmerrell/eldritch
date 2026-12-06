package syntax

import (
	"fmt"
	"sort"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_go "github.com/tree-sitter/tree-sitter-go/bindings/go"
)

// Parser is the entry point for both syntax highlighting and structure querying.
type Parser struct {
	tree           *tree_sitter.Tree
	highlightQuery *tree_sitter.Query
	captureNames   []string

	// TODO: this is temporary I need to hook the piece tree directly into this I think
	contents []byte
}

// Span represents the capture name between offsets of a document. So a document's
// syntax highlighting is represented by a list of spans for style application.
type Span struct {
	Start   uint
	End     uint
	Capture string // "function.method", etc.
}

// NewParser creates a new tree-sitter parser for the contents. The filetype was
// previously inferred. Remember to "Close" the parser when done with it.
func NewParser(bufferContents []byte, filetype string) (*Parser, error) {
	goLanguage := tree_sitter.NewLanguage(tree_sitter_go.Language())

	parser := tree_sitter.NewParser()
	defer parser.Close()
	parser.SetLanguage(goLanguage)

	tree := parser.Parse(bufferContents, nil)

	highlightQuery, queryErr := tree_sitter.NewQuery(goLanguage, queryHighlightsGo)
	if queryErr != nil {
		return nil, fmt.Errorf("compiling go highlight query: %w", queryErr)
	}

	return &Parser{
		tree:           tree,
		contents:       bufferContents,
		highlightQuery: highlightQuery,
		captureNames:   highlightQuery.CaptureNames(),
	}, nil
}

// Close and cleanup the CGO tree-sitter things
func (p *Parser) Close() {
	if p.highlightQuery != nil {
		p.highlightQuery.Close()
	}

	if p.tree != nil {
		p.tree.Close()
	}
}

// nodeRange is a key to make keeping the last winning match easy.
type nodeRange struct {
	start uint
	end   uint
}

// winningCapture holds the winning span and the index used.
type winningCapture struct {
	patternIndex uint
	span         Span
}

// Highlights returns all highlight captures for the given range.
func (p *Parser) highlights(start, end uint) []Span {
	queryCursor := tree_sitter.NewQueryCursor()
	defer queryCursor.Close()
	queryCursor.SetByteRange(start, end)

	captures := queryCursor.Captures(p.highlightQuery, p.tree.RootNode(), p.contents)

	// convert the captures into a map of winners. Since this is using the Helix queries
	// the lowest query in the file wins. This means for a range the last match will
	// always win.
	winners := map[nodeRange]winningCapture{}
	for {
		match, index := captures.Next()
		if match == nil {
			break
		}

		capture := match.Captures[index]
		candidate := Span{
			Start:   capture.Node.StartByte(),
			End:     capture.Node.EndByte(),
			Capture: p.captureNames[capture.Index],
		}

		key := nodeRange{candidate.Start, candidate.End}

		existing, seen := winners[key]
		if !seen || match.PatternIndex > existing.patternIndex {
			winners[key] = winningCapture{span: candidate, patternIndex: match.PatternIndex}
		}
	}

	// convert the winners map into an in order sequence of spans
	spans := make([]Span, 0, len(winners))
	for _, winner := range winners {
		spans = append(spans, winner.span)
	}
	sort.Slice(spans, func(left, right int) bool {
		if spans[left].Start != spans[right].Start {
			return spans[left].Start < spans[right].Start
		}
		return spans[left].End > spans[right].End
	})

	return spans
}

// SyntaxCaptures returns the highlight captures for each byte between start and end.
// This should make rendering pretty simple because we can just iterate and only
// switch styles when the current doesn't match the previous.
//
// This will also return "" for bytes that don't have any matches.
func (p *Parser) SyntaxCaptures(start, end uint) []string {
	captures := make([]string, end-start)

	for _, span := range p.highlights(start, end) {
		from := max(span.Start, start)
		to := min(span.End, end)

		for offset := from; offset < to; offset++ {
			captures[offset-start] = span.Capture
		}
	}

	return captures
}
