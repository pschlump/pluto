package rank_fusion_test

import (
	"fmt"

	"github.com/pschlump/pluto/rank_fusion"
)

func ExampleFuse() {
	lexical := []string{"go-generics", "graphs", "bm25"}
	semantic := []string{"bm25", "go-generics", "embeddings"}
	for _, result := range rank_fusion.Fuse(lexical, semantic) {
		fmt.Printf("%s %.6f\n", result.ID, result.Score)
	}
	// Output:
	// go-generics 0.032522
	// bm25 0.032266
	// graphs 0.016129
	// embeddings 0.015873
}
