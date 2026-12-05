/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package analysis_test

import (
	"fmt"

	"github.com/pschlump/pluto/analysis"
)

func ExamplePipeline() {
	pipeline := analysis.New(
		analysis.WhitespaceTokenizer,
		analysis.LowerCaseFilter(),
		analysis.StopWordsFilter("the"),
		analysis.PorterStemmerFilter(),
	)
	tokens := pipeline.Analyze("The quick foxes")
	for _, token := range tokens {
		fmt.Printf("%s offset=%d:%d increment=%d\n", token.Term, token.StartOffset, token.EndOffset, token.PositionIncrement)
	}
	// Output:
	// quick offset=4:9 increment=2
	// fox offset=10:15 increment=1
}
