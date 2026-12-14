package verification

import (
	"slices"
	"sync"
	"testing"

	"github.com/pschlump/pluto/queue_ts"
	"github.com/pschlump/pluto/stack_ts"
	"github.com/pschlump/pluto/stream_ts"
	"github.com/pschlump/pluto/union_find_ts"
)

func TestPhase37LinearContainersAndSnapshots(t *testing.T) {
	var stack stack_ts.Stack[int]
	var queue queue_ts.Queue[int]
	var wg sync.WaitGroup
	for worker := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 100 {
				stack.Push(worker*100 + i)
				queue.Enqueue(worker*100 + i)
			}
		}()
	}
	wg.Wait()
	if stack.Len() != 800 || queue.Len() != 800 {
		t.Fatalf("lengths = %d/%d", stack.Len(), queue.Len())
	}
	seq := stack.All()
	for range 100 {
		stack.Push(-1)
	}
	seen := 0
	for range seq {
		seen++
	}
	if seen != 800 {
		t.Fatalf("snapshot visited %d elements", seen)
	}
	for range 800 {
		if _, err := queue.Dequeue(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPhase37UnionFindAndCompoundStream(t *testing.T) {
	uf := union_find_ts.NewUnionFind(64)
	var wg sync.WaitGroup
	for worker := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 63 {
				uf.Union(i, i+1)
				uf.Find((worker + i) % 64)
			}
		}()
	}
	wg.Wait()
	if uf.Count() != 1 || !uf.Connected(0, 63) {
		t.Fatalf("union-find count=%d", uf.Count())
	}
	var stream stream_ts.Stream
	stream.Lock()
	if _, err := stream.NlAdd(stream_ts.ID{Ms: 1, Seq: stream_ts.AutoSeq}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := stream.NlAdd(stream_ts.ID{Ms: 1, Seq: stream_ts.AutoSeq}, nil); err != nil {
		t.Fatal(err)
	}
	stream.Unlock()
	snapshot := slices.Collect(stream.Range(stream_ts.MinID, stream_ts.MaxID, 0))
	stream.Delete(stream_ts.ID{Ms: 1})
	if stream.Len() != 1 || len(snapshot) != 2 {
		t.Fatal("compound operation or snapshot changed")
	}
	for range snapshot {
	}
}
