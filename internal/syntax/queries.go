package syntax

import _ "embed"

// Since this is just for me I only need to implement the languages that I use and care
// about. So just embedding all of the necessary files should be good enough.

//go:embed queries/go/highlights.scm
var queryHighlightsGo string
