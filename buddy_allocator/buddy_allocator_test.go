package buddy_allocator

import (
	"errors"
	"math/rand"
	"sort"
	"testing"
)

func mustAllocator(t *testing.T, capacity, minBlock int) *Allocator {
	t.Helper()
	a, err := New(make([]byte, capacity), minBlock)
	if err != nil {
		t.Fatalf("New(%d,%d): %v", capacity, minBlock, err)
	}
	return a
}

func mustAllocate(t *testing.T, a *Allocator, size int) int {
	t.Helper()
	offset, err := a.Allocate(size)
	if err != nil {
		t.Fatalf("Allocate(%d): %v", size, err)
	}
	return offset
}

func TestValidation(t *testing.T) {
	for _, capacity := range []int{0, 1 - 2, 3, 12, 1000} {
		if _, err := New(make([]byte, max(capacity, 0)), 1); !errors.Is(err, ErrInvalidCapacity) {
			t.Errorf("capacity %d: %v", capacity, err)
		}
	}
	for _, minBlock := range []int{0, -1, 3, 12, 2048} {
		if _, err := New(make([]byte, 1024), minBlock); !errors.Is(err, ErrInvalidMinBlock) {
			t.Errorf("minBlock %d: %v", minBlock, err)
		}
	}
	var zero *Allocator
	if _, err := zero.Allocate(1); !errors.Is(err, ErrUninitialized) {
		t.Fatal(err)
	}
	if err := zero.Free(0); !errors.Is(err, ErrUninitialized) {
		t.Fatal(err)
	}
	if zero.Capacity() != 0 || zero.Available() != 0 || zero.LargestAvailable() != 0 {
		t.Fatal("zero-value statistics are nonzero")
	}
	a := mustAllocator(t, 1024, 16)
	for _, size := range []int{0, -1} {
		if _, err := a.Allocate(size); !errors.Is(err, ErrInvalidSize) {
			t.Errorf("size %d: %v", size, err)
		}
	}
	if _, err := a.Allocate(1025); !errors.Is(err, ErrOutOfMemory) {
		t.Fatal(err)
	}
}

func TestSplittingAlignmentAndStatistics(t *testing.T) {
	storage := make([]byte, 1024)
	for i := range storage {
		storage[i] = 0xa5
	}
	a, err := New(storage, 16)
	if err != nil {
		t.Fatal(err)
	}
	if a.Capacity() != 1024 || a.MinBlockSize() != 16 || a.Available() != 1024 || a.Allocated() != 0 || a.LargestAvailable() != 1024 {
		t.Fatal("incorrect initial statistics")
	}
	first := mustAllocate(t, a, 1)
	second := mustAllocate(t, a, 16)
	third := mustAllocate(t, a, 17)
	if first != 0 || second != 16 || third != 32 {
		t.Fatalf("offsets = %d,%d,%d", first, second, third)
	}
	for _, offset := range []int{first, second, third} {
		size, ok := a.BlockSize(offset)
		if !ok || offset%size != 0 {
			t.Errorf("offset %d size %d ok %v", offset, size, ok)
		}
	}
	if a.Allocated() != 64 || a.Available() != 960 || a.LargestAvailable() != 512 {
		t.Fatalf("allocated=%d available=%d largest=%d", a.Allocated(), a.Available(), a.LargestAvailable())
	}
	if _, ok := a.BlockSize(8); ok {
		t.Fatal("interior offset reported as allocated")
	}
	for i, value := range storage {
		if value != 0xa5 {
			t.Fatalf("storage modified at %d", i)
		}
	}
}

func TestFreeErrors(t *testing.T) {
	a := mustAllocator(t, 1024, 16)
	offset := mustAllocate(t, a, 16)
	if err := a.Free(offset + 1); !errors.Is(err, ErrInvalidFree) {
		t.Fatal(err)
	}
	if err := a.Free(-1); !errors.Is(err, ErrInvalidFree) {
		t.Fatal(err)
	}
	if err := a.Free(1024); !errors.Is(err, ErrInvalidFree) {
		t.Fatal(err)
	}
	if err := a.Free(offset); err != nil {
		t.Fatal(err)
	}
	if err := a.Free(offset); !errors.Is(err, ErrDoubleFree) {
		t.Fatal(err)
	}
	if got := mustAllocate(t, a, 16); got != offset {
		t.Fatalf("reallocated offset %d, want %d", got, offset)
	}
	if err := a.Free(offset); err != nil {
		t.Fatal("free after reallocation:", err)
	}
	other := mustAllocate(t, a, 64)
	if err := a.Free(other + 16); !errors.Is(err, ErrInvalidFree) {
		t.Fatal("interior current allocation:", err)
	}
}

func TestCoalescingAndExhaustion(t *testing.T) {
	a := mustAllocator(t, 1024, 16)
	offsets := make([]int, 4)
	for i := range offsets {
		offsets[i] = mustAllocate(t, a, 16)
	}
	for _, i := range []int{0, 1, 2, 3} {
		if err := a.Free(offsets[i]); err != nil {
			t.Fatal(err)
		}
	}
	if got := mustAllocate(t, a, 64); got != 0 {
		t.Fatalf("coalesced allocation offset %d", got)
	}

	full := mustAllocator(t, 1024, 16)
	blocks := make([]int, 8)
	for i := range blocks {
		blocks[i] = mustAllocate(t, full, 128)
	}
	if _, err := full.Allocate(1); !errors.Is(err, ErrOutOfMemory) {
		t.Fatal("expected exhaustion:", err)
	}
	for _, offset := range blocks {
		if err := full.Free(offset); err != nil {
			t.Fatal(err)
		}
	}
	if full.Allocated() != 0 || full.Available() != 1024 || full.LargestAvailable() != 1024 {
		t.Fatal("full coalescing did not restore capacity")
	}
	if got := mustAllocate(t, full, 1024); got != 0 {
		t.Fatalf("whole-capacity offset %d", got)
	}
}

func TestFragmentation(t *testing.T) {
	a := mustAllocator(t, 1024, 16)
	offsets := []int{mustAllocate(t, a, 256), mustAllocate(t, a, 256), mustAllocate(t, a, 256), mustAllocate(t, a, 256)}
	if err := a.Free(offsets[0]); err != nil {
		t.Fatal(err)
	}
	if err := a.Free(offsets[2]); err != nil {
		t.Fatal(err)
	}
	if a.Available() != 512 || a.LargestAvailable() != 256 {
		t.Fatalf("available=%d largest=%d", a.Available(), a.LargestAvailable())
	}
	if _, err := a.Allocate(512); !errors.Is(err, ErrOutOfMemory) {
		t.Fatal("fragmented allocator unexpectedly allocated 512:", err)
	}
}

func TestRandomizedModel(t *testing.T) {
	rng := rand.New(rand.NewSource(33))
	for trial := 0; trial < 150; trial++ {
		a := mustAllocator(t, 256, 8)
		type allocation struct {
			size int
		}
		live := make(map[int]allocation)
		occupied := make([]bool, 256)
		allocatedBytes := 0
		for step := 0; step < 500; step++ {
			if len(live) == 0 || rng.Intn(100) < 60 {
				request := 1 + rng.Intn(80)
				offset, err := a.Allocate(request)
				if err != nil {
					if !errors.Is(err, ErrOutOfMemory) {
						t.Fatal(err)
					}
					continue
				}
				size, ok := a.BlockSize(offset)
				if !ok || offset < 0 || offset+size > 256 || offset%size != 0 {
					t.Fatalf("invalid allocation offset=%d size=%d", offset, size)
				}
				for i := offset; i < offset+size; i++ {
					if occupied[i] {
						t.Fatalf("overlap at %d", i)
					}
					occupied[i] = true
				}
				live[offset] = allocation{size: size}
				allocatedBytes += size
			} else {
				keys := make([]int, 0, len(live))
				for offset := range live {
					keys = append(keys, offset)
				}
				sort.Ints(keys)
				offset := keys[rng.Intn(len(keys))]
				if err := a.Free(offset); err != nil {
					t.Fatal(err)
				}
				size := live[offset].size
				for i := offset; i < offset+size; i++ {
					occupied[i] = false
				}
				delete(live, offset)
				allocatedBytes -= size
				if err := a.Free(offset); !errors.Is(err, ErrDoubleFree) && !errors.Is(err, ErrInvalidFree) {
					t.Fatalf("unexpected repeated-free error: %v", err)
				}
			}
			if a.Allocated() != allocatedBytes || a.Available() != 256-allocatedBytes {
				t.Fatalf("statistics mismatch allocated=%d want=%d", a.Allocated(), allocatedBytes)
			}
		}
		for offset := range live {
			if err := a.Free(offset); err != nil {
				t.Fatal(err)
			}
		}
		if got := mustAllocate(t, a, 256); got != 0 {
			t.Fatalf("final coalesced offset %d", got)
		}
	}
}

func TestConcurrentIndependentAllocators(t *testing.T) {
	done := make(chan error, 8)
	for worker := 0; worker < cap(done); worker++ {
		go func() {
			a, err := New(make([]byte, 4096), 16)
			if err != nil {
				done <- err
				return
			}
			for iteration := 0; iteration < 1000; iteration++ {
				offset, err := a.Allocate(100)
				if err != nil {
					done <- err
					return
				}
				if err := a.Free(offset); err != nil {
					done <- err
					return
				}
			}
			done <- nil
		}()
	}
	for range cap(done) {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
}

func BenchmarkAllocateFree(b *testing.B) {
	for _, capacity := range []int{4096, 65536} {
		b.Run(formatCapacity(capacity), func(b *testing.B) {
			a, err := New(make([]byte, capacity), 16)
			if err != nil {
				b.Fatal(err)
			}
			offsets := make([]int, 32)
			b.ReportAllocs()
			b.ResetTimer()
			for iteration := 0; iteration < b.N; iteration++ {
				for i := range offsets {
					offsets[i], err = a.Allocate(1 + (i*37)%80)
					if err != nil {
						b.Fatal(err)
					}
				}
				for _, offset := range offsets {
					if err := a.Free(offset); err != nil {
						b.Fatal(err)
					}
				}
			}
		})
	}
}

func BenchmarkSlicePool(b *testing.B) {
	for _, capacity := range []int{4096, 65536} {
		b.Run(formatCapacity(capacity), func(b *testing.B) {
			pool := newSlicePool(capacity)
			offsets := make([]int, 32)
			b.ReportAllocs()
			b.ResetTimer()
			for iteration := 0; iteration < b.N; iteration++ {
				for i := range offsets {
					offsets[i] = pool.allocate(1 + (i*37)%80)
				}
				for i, offset := range offsets {
					pool.freeBlock(offset, 1+(i*37)%80)
				}
			}
		})
	}
}

func formatCapacity(capacity int) string {
	if capacity == 4096 {
		return "capacity4096"
	}
	return "capacity65536"
}

type slicePool struct {
	next int
	free map[int][]int
}

func newSlicePool(capacity int) *slicePool {
	return &slicePool{free: make(map[int][]int)}
}

func roundedSize(size int) int {
	block := 16
	for block < size {
		block *= 2
	}
	return block
}

func (p *slicePool) allocate(size int) int {
	block := roundedSize(size)
	free := p.free[block]
	if len(free) != 0 {
		offset := free[len(free)-1]
		p.free[block] = free[:len(free)-1]
		return offset
	}
	offset := p.next
	p.next += block
	return offset
}

func (p *slicePool) freeBlock(offset, size int) {
	block := roundedSize(size)
	p.free[block] = append(p.free[block], offset)
}
