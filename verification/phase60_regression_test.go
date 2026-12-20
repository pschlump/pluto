package verification

import (
	"errors"
	"math/rand"
	"slices"
	"testing"

	"github.com/pschlump/pluto/buddy_allocator"
)

type phase60BuddyModel struct {
	capacity  int
	minimum   int
	free      map[int]map[int]struct{}
	allocated map[int]int
	bytes     int
}

func newPhase60BuddyModel(capacity, minimum int) *phase60BuddyModel {
	return &phase60BuddyModel{capacity: capacity, minimum: minimum, free: map[int]map[int]struct{}{capacity: {0: {}}}, allocated: make(map[int]int)}
}

func phase60MinOffset(blocks map[int]struct{}) (int, bool) {
	minimum := -1
	for offset := range blocks {
		if minimum < 0 || offset < minimum {
			minimum = offset
		}
	}
	return minimum, minimum >= 0
}

func (m *phase60BuddyModel) allocate(request int) (int, error) {
	if request <= 0 {
		return 0, buddy_allocator.ErrInvalidSize
	}
	target := m.minimum
	for target < request {
		target *= 2
	}
	if target > m.capacity {
		return 0, buddy_allocator.ErrOutOfMemory
	}
	size := target
	var offset int
	for {
		var ok bool
		offset, ok = phase60MinOffset(m.free[size])
		if ok {
			break
		}
		size *= 2
		if size > m.capacity {
			return 0, buddy_allocator.ErrOutOfMemory
		}
	}
	for size > target {
		delete(m.free[size], offset)
		size /= 2
		if m.free[size] == nil {
			m.free[size] = make(map[int]struct{})
		}
		m.free[size][offset] = struct{}{}
		m.free[size][offset+size] = struct{}{}
	}
	delete(m.free[target], offset)
	m.allocated[offset] = target
	m.bytes += target
	return offset, nil
}

func (m *phase60BuddyModel) freeBlock(offset int) error {
	size, ok := m.allocated[offset]
	if !ok {
		return buddy_allocator.ErrInvalidFree
	}
	delete(m.allocated, offset)
	m.bytes -= size
	for size < m.capacity {
		buddy := offset ^ size
		if _, ok := m.free[size][buddy]; !ok {
			break
		}
		delete(m.free[size], buddy)
		offset = min(offset, buddy)
		size *= 2
	}
	m.free[size][offset] = struct{}{}
	return nil
}

func (m *phase60BuddyModel) largest() int {
	largest := 0
	for size, blocks := range m.free {
		if len(blocks) > 0 {
			largest = max(largest, size)
		}
	}
	return largest
}

func TestPhase60BuddyAllocatorIndependentModel(t *testing.T) {
	for trial := 0; trial < 100; trial++ {
		rng := rand.New(rand.NewSource(6000 + int64(trial)))
		minimum := 1 << rng.Intn(5)
		capacity := minimum << rng.Intn(5)
		allocator, err := buddy_allocator.New(make([]byte, capacity), minimum)
		if err != nil {
			t.Fatal(err)
		}
		model := newPhase60BuddyModel(capacity, minimum)
		occupied := make([]bool, capacity)
		for step := 0; step < 250; step++ {
			if len(model.allocated) == 0 || rng.Intn(100) < 62 {
				request := 1 + rng.Intn(capacity+8)
				gotOffset, gotErr := allocator.Allocate(request)
				wantOffset, wantErr := model.allocate(request)
				if !errors.Is(gotErr, wantErr) || (gotErr == nil) != (wantErr == nil) {
					t.Fatalf("trial %d step %d Allocate(%d) error=%v want %v", trial, step, request, gotErr, wantErr)
				}
				if gotErr == nil {
					if gotOffset != wantOffset {
						t.Fatalf("trial %d step %d Allocate(%d) offset=%d want %d", trial, step, request, gotOffset, wantOffset)
					}
					size, ok := allocator.BlockSize(gotOffset)
					if !ok || size != model.allocated[gotOffset] || size < request || size < minimum || size&(size-1) != 0 || gotOffset%size != 0 {
						t.Fatalf("invalid allocation offset=%d size=%d request=%d ok=%v", gotOffset, size, request, ok)
					}
					for index := gotOffset; index < gotOffset+size; index++ {
						if occupied[index] {
							t.Fatalf("overlapping allocation at byte %d", index)
						}
						occupied[index] = true
					}
				}
			} else {
				offsets := make([]int, 0, len(model.allocated))
				for offset := range model.allocated {
					offsets = append(offsets, offset)
				}
				slices.Sort(offsets)
				offset := offsets[rng.Intn(len(offsets))]
				size := model.allocated[offset]
				if err := allocator.Free(offset); err != nil {
					t.Fatal(err)
				}
				if err := model.freeBlock(offset); err != nil {
					t.Fatal(err)
				}
				for index := offset; index < offset+size; index++ {
					occupied[index] = false
				}
				if _, ok := allocator.BlockSize(offset); ok {
					t.Fatalf("freed offset %d remains allocated", offset)
				}
				if err := allocator.Free(offset); !errors.Is(err, buddy_allocator.ErrDoubleFree) && !errors.Is(err, buddy_allocator.ErrInvalidFree) {
					t.Fatalf("repeated free error=%v", err)
				}
			}
			if allocator.Allocated() != model.bytes || allocator.Available() != capacity-model.bytes || allocator.LargestAvailable() != model.largest() {
				t.Fatalf("trial %d step %d statistics=(%d,%d,%d), want (%d,%d,%d), model free=%v allocated=%v", trial, step, allocator.Allocated(), allocator.Available(), allocator.LargestAvailable(), model.bytes, capacity-model.bytes, model.largest(), model.free, model.allocated)
			}
		}
		offsets := make([]int, 0, len(model.allocated))
		for offset := range model.allocated {
			offsets = append(offsets, offset)
		}
		slices.Sort(offsets)
		for _, offset := range offsets {
			if err := allocator.Free(offset); err != nil {
				t.Fatal(err)
			}
			if err := model.freeBlock(offset); err != nil {
				t.Fatal(err)
			}
		}
		if allocator.Available() != capacity || allocator.LargestAvailable() != capacity {
			t.Fatalf("trial %d did not coalesce to capacity", trial)
		}
		if offset, err := allocator.Allocate(capacity); err != nil || offset != 0 {
			t.Fatalf("whole-capacity allocation offset=%d err=%v", offset, err)
		}
	}
}

func TestPhase60BuddyAllocatorAlignmentAndFailureAtomicity(t *testing.T) {
	for minimum := 1; minimum <= 32; minimum *= 2 {
		allocator, err := buddy_allocator.New(make([]byte, 256), minimum)
		if err != nil {
			t.Fatal(err)
		}
		var offsets []int
		for request := 1; request <= 65; request++ {
			offset, err := allocator.Allocate(request)
			if err != nil {
				if !errors.Is(err, buddy_allocator.ErrOutOfMemory) {
					t.Fatal(err)
				}
				break
			}
			size, ok := allocator.BlockSize(offset)
			if !ok || size < request || size < minimum || size > 2*request && size > 2*minimum || offset%size != 0 {
				t.Fatalf("request=%d offset=%d size=%d ok=%v", request, offset, size, ok)
			}
			offsets = append(offsets, offset)
			allocated, available, largest := allocator.Allocated(), allocator.Available(), allocator.LargestAvailable()
			if _, err := allocator.Allocate(257); !errors.Is(err, buddy_allocator.ErrOutOfMemory) {
				t.Fatal(err)
			}
			if allocator.Allocated() != allocated || allocator.Available() != available || allocator.LargestAvailable() != largest {
				t.Fatal("oversized allocation changed allocator state")
			}
		}
		for index := len(offsets) - 1; index >= 0; index -= 2 {
			if err := allocator.Free(offsets[index]); err != nil {
				t.Fatal(err)
			}
		}
		for index := len(offsets) % 2; index < len(offsets); index += 2 {
			if err := allocator.Free(offsets[index]); err != nil {
				t.Fatal(err)
			}
		}
		if allocator.Allocated() != 0 || allocator.Available() != 256 || allocator.LargestAvailable() != 256 {
			t.Fatal("alternating frees did not fully coalesce")
		}
	}
}
