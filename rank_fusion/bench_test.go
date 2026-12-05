package rank_fusion_test

import (
	"fmt"
	"testing"

	"github.com/pschlump/pluto/rank_fusion"
)

func BenchmarkFuse(b *testing.B) {
	left, right := make([]string, 1000), make([]string, 1000)
	for index := range left {
		left[index] = fmt.Sprintf("doc-%d", index)
		right[index] = fmt.Sprintf("doc-%d", 500+index)
	}
	b.ResetTimer()
	for b.Loop() {
		if len(rank_fusion.Fuse(left, right)) != 1500 {
			b.Fatal("unexpected fusion size")
		}
	}
}
