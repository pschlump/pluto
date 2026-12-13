package verification

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"testing"

	"github.com/pschlump/pluto/bloom"
	bf "github.com/pschlump/pluto/bloom_filter"
	"github.com/pschlump/pluto/hashing"
	"github.com/pschlump/pluto/hyperloglog"
)

func phase28Murmur2(data []byte) uint32 {
	const multiplier = 0x5bd1e995
	h := uint32(552211) ^ uint32(len(data))
	for len(data) >= 4 {
		k := binary.LittleEndian.Uint32(data)
		data = data[4:]
		k *= multiplier
		k ^= k >> 24
		k *= multiplier
		h *= multiplier
		h ^= k
	}
	switch len(data) {
	case 3:
		h ^= uint32(data[2]) << 16
		fallthrough
	case 2:
		h ^= uint32(data[1]) << 8
		fallthrough
	case 1:
		h ^= uint32(data[0])
		h *= multiplier
	}
	h ^= h >> 13
	h *= multiplier
	h ^= h >> 15
	return h
}

func phase28SuperFastHash(data []byte) uint32 {
	if len(data) == 0 {
		return 0
	}
	h := uint32(len(data))
	remainder := len(data) & 3
	for len(data) >= 4 {
		h += uint32(binary.LittleEndian.Uint16(data))
		tmp := uint32(binary.LittleEndian.Uint16(data[2:]))<<11 ^ h
		h = h<<16 ^ tmp
		data = data[4:]
		h += h >> 11
	}
	switch remainder {
	case 3:
		h += uint32(binary.LittleEndian.Uint16(data))
		h ^= h << 16
		h ^= uint32(int32(int8(data[2])) << 18)
		h += h >> 11
	case 2:
		h += uint32(binary.LittleEndian.Uint16(data))
		h ^= h << 11
		h += h >> 17
	case 1:
		h += uint32(int32(int8(data[0])))
		h ^= h << 10
		h += h >> 1
	}
	h ^= h << 3
	h += h >> 5
	h ^= h << 4
	h += h >> 17
	h ^= h << 25
	h += h >> 6
	return h
}

func phase28ClassicEncoding(values [][]byte, m uint64, k int) []byte {
	words := make([]uint64, (m+63)/64)
	for _, value := range values {
		h1 := uint64(phase28Murmur2(value))
		step := uint64(phase28SuperFastHash(value)) % m
		if step == 0 {
			step = 1
		}
		position := h1 % m
		for range k {
			words[position/64] |= uint64(1) << (position & 63)
			position += step
			if position >= m {
				position -= m
			}
		}
	}
	encoded := make([]byte, 24+8*len(words))
	binary.LittleEndian.PutUint64(encoded, m)
	binary.LittleEndian.PutUint64(encoded[8:], uint64(k))
	binary.LittleEndian.PutUint64(encoded[16:], uint64(len(values)))
	for i, word := range words {
		binary.LittleEndian.PutUint64(encoded[24+i*8:], word)
	}
	return encoded
}

func TestPhase28ClassicBloomMatchesFrozenReference(t *testing.T) {
	rng := rand.New(rand.NewSource(2810))
	for _, shape := range []struct {
		m uint64
		k int
	}{{1, 1}, {64, 3}, {1000, 7}, {100003, 13}} {
		filter := bloom.NewBloomBits(shape.m, shape.k)
		var values [][]byte
		for i := 0; i < 200; i++ {
			value := make([]byte, i%37)
			rng.Read(value)
			values = append(values, value)
			filter.Add(value)
		}
		if want := phase28ClassicEncoding(values, shape.m, shape.k); !bytes.Equal(filter.Bytes(), want) {
			t.Fatalf("shape %d/%d differs from frozen double-hash reference", shape.m, shape.k)
		}
		for _, value := range values {
			if !filter.MayContain(value) || !filter.TestAndSet(value) {
				t.Fatalf("shape %d/%d false negative", shape.m, shape.k)
			}
		}
		clone := filter.Clone()
		filter.Reset()
		if !filter.IsEmpty() || filter.Added() != 0 || clone.IsEmpty() {
			t.Fatal("Reset changed the clone or failed to clear counters")
		}
	}
}

func phase28GenericEncoding[T any](values []T, bits uint64, hashes int, funnel hashing.Funnel[T]) []byte {
	words := make([]uint64, (bits+63)/64)
	addressable := uint64(len(words)) * 64
	for _, value := range values {
		code := hashing.HashObject(value, funnel, hashing.Murmur3_128()).Bytes()
		h1, h2 := binary.LittleEndian.Uint64(code), binary.LittleEndian.Uint64(code[8:])
		combined := h1
		for range hashes {
			position := (combined & math.MaxInt64) % addressable
			words[position/64] |= uint64(1) << (position & 63)
			combined += h2
		}
	}
	encoded := make([]byte, 16+8*len(words))
	copy(encoded, []byte{'P', 'B', 'F', 1})
	binary.LittleEndian.PutUint64(encoded[4:], addressable)
	binary.LittleEndian.PutUint32(encoded[12:], uint32(hashes))
	for i, word := range words {
		binary.LittleEndian.PutUint64(encoded[16+i*8:], word)
	}
	return encoded
}

func TestPhase28GenericBloomMatchesHashObject(t *testing.T) {
	rng := rand.New(rand.NewSource(2811))
	for _, shape := range []struct {
		bits   uint64
		hashes int
	}{{1, 1}, {64, 3}, {1000, 7}, {100003, 13}} {
		filter := bf.NewWithBits(shape.bits, shape.hashes, hashing.StringFunnel)
		values := make([]string, 200)
		for i := range values {
			data := make([]byte, i%41)
			rng.Read(data)
			values[i] = string(data)
			filter.Put(values[i])
		}
		if want := phase28GenericEncoding(values, shape.bits, shape.hashes, hashing.StringFunnel); !bytes.Equal(filter.Bytes(), want) {
			t.Fatalf("shape %d/%d differs from HashObject reference", shape.bits, shape.hashes)
		}
		decoded, err := bf.FromBytes(filter.Bytes(), hashing.StringFunnel)
		if err != nil {
			t.Fatal(err)
		}
		for _, value := range values {
			if !decoded.MightContain(value) {
				t.Fatal("decoded filter has a false negative")
			}
		}
		var guava bytes.Buffer
		if err := filter.WriteGuavaTo(&guava); err != nil {
			t.Fatal(err)
		}
		fromGuava, err := bf.FromGuavaBytes(guava.Bytes(), hashing.StringFunnel)
		if err != nil || !bytes.Equal(fromGuava.Bytes(), filter.Bytes()) {
			t.Fatalf("Guava round trip differs: %v", err)
		}
	}
}

func TestPhase28BloomMergeAndCodecRejection(t *testing.T) {
	classicParts := []*bloom.Bloom{bloom.NewBloomBits(4096, 5), bloom.NewBloomBits(4096, 5), bloom.NewBloomBits(4096, 5)}
	classicAll := bloom.NewBloomBits(4096, 5)
	genericParts := []*bf.BloomFilter[string]{bf.NewWithBits(4096, 5, hashing.StringFunnel), bf.NewWithBits(4096, 5, hashing.StringFunnel), bf.NewWithBits(4096, 5, hashing.StringFunnel)}
	genericAll := bf.NewWithBits(4096, 5, hashing.StringFunnel)
	for i := 0; i < 1500; i++ {
		value := []byte(fmt.Sprintf("value-%d", i))
		classicParts[i%3].Add(value)
		classicAll.Add(value)
		genericParts[i%3].Put(string(value))
		genericAll.Put(string(value))
	}
	classicMerged := bloom.NewBloomBits(4096, 5)
	classicMerged.Merge(classicParts...)
	if !bytes.Equal(classicMerged.Bytes()[:16], classicAll.Bytes()[:16]) || !bytes.Equal(classicMerged.Bytes()[24:], classicAll.Bytes()[24:]) {
		t.Fatal("classic partition merge differs from all-in-one filter")
	}
	genericMerged := bf.NewWithBits(4096, 5, hashing.StringFunnel)
	if err := genericMerged.Merge(genericParts...); err != nil || !bytes.Equal(genericMerged.Bytes(), genericAll.Bytes()) {
		t.Fatalf("generic partition merge differs: %v", err)
	}
	for _, data := range [][]byte{nil, classicAll.Bytes()[:23], append(classicAll.Bytes(), 0)} {
		if _, err := bloom.BloomFromBytes(data); err == nil {
			t.Fatal("classic decoder accepted malformed length")
		}
	}
	padding := bloom.NewBloomBits(65, 1).Bytes()
	binary.LittleEndian.PutUint64(padding[32:], 1<<63)
	if _, err := bloom.BloomFromBytes(padding); !errors.Is(err, bloom.ErrBadBits) {
		t.Fatalf("classic padding error = %v", err)
	}
	for _, data := range [][]byte{nil, genericAll.Bytes()[:15], append(genericAll.Bytes(), 0)} {
		if _, err := bf.FromBytes(data, hashing.StringFunnel); err == nil {
			t.Fatal("PBF decoder accepted malformed length")
		}
	}
	badMagic := append([]byte(nil), genericAll.Bytes()...)
	badMagic[3]++
	if _, err := bf.FromBytes(badMagic, hashing.StringFunnel); !errors.Is(err, bf.ErrUnsupportedFormat) {
		t.Fatalf("PBF version error = %v", err)
	}
	paddingPBF := bf.NewWithBits(128, 1, hashing.StringFunnel).Bytes()
	binary.LittleEndian.PutUint64(paddingPBF[4:], 65)
	binary.LittleEndian.PutUint64(paddingPBF[24:], 1<<63)
	if _, err := bf.FromBytes(paddingPBF, hashing.StringFunnel); !errors.Is(err, bf.ErrInvalidEncoding) {
		t.Fatalf("PBF padding error = %v", err)
	}
	var guava bytes.Buffer
	if err := genericAll.WriteGuavaTo(&guava); err != nil {
		t.Fatal(err)
	}
	for _, length := range []int{0, 1, 5, len(guava.Bytes()) - 1} {
		if _, err := bf.FromGuavaBytes(guava.Bytes()[:length], hashing.StringFunnel); err == nil {
			t.Fatalf("Guava decoder accepted truncation to %d", length)
		}
	}
}

func phase28PackRegisters(registers []uint8) []byte {
	packed := make([]byte, hyperloglog.DenseSize)
	for i, value := range registers {
		bit := i * hyperloglog.RegisterBits
		packed[bit/8] |= value << (bit & 7)
		if bit&7 > 8-hyperloglog.RegisterBits {
			packed[bit/8+1] |= value >> (8 - (bit & 7))
		}
	}
	return packed
}

func TestPhase28HLLPackingAndMaxMerge(t *testing.T) {
	rng := rand.New(rand.NewSource(2812))
	left := make([]uint8, hyperloglog.Registers)
	right := make([]uint8, hyperloglog.Registers)
	want := make([]uint8, hyperloglog.Registers)
	for i := range left {
		left[i], right[i] = uint8(rng.Intn(52)), uint8(rng.Intn(52))
		want[i] = max(left[i], right[i])
	}
	a, err := hyperloglog.HllFromBytes(phase28PackRegisters(left))
	if err != nil {
		t.Fatal(err)
	}
	b, err := hyperloglog.HllFromBytes(phase28PackRegisters(right))
	if err != nil {
		t.Fatal(err)
	}
	a.Merge(b)
	if got := a.Bytes(); !bytes.Equal(got, phase28PackRegisters(want)) {
		t.Fatal("packed register-wise maximum differs from independent oracle")
	}
	invalid := phase28PackRegisters(left)
	invalid[0] = 52
	if _, err := hyperloglog.HllFromBytes(invalid); !errors.Is(err, hyperloglog.ErrBadRegister) {
		t.Fatalf("invalid rank error = %v", err)
	}
	if _, err := hyperloglog.HllFromBytes(invalid[:len(invalid)-1]); !errors.Is(err, hyperloglog.ErrBadLength) {
		t.Fatalf("invalid length error = %v", err)
	}
}

func TestPhase28HLLLinearCountingSelection(t *testing.T) {
	for _, occupied := range []int{1, 100, 1000, 5000, 10000} {
		registers := make([]uint8, hyperloglog.Registers)
		for i := 0; i < occupied; i++ {
			registers[i] = 1
		}
		h, err := hyperloglog.HllFromBytes(phase28PackRegisters(registers))
		if err != nil {
			t.Fatal(err)
		}
		zeros := hyperloglog.Registers - occupied
		want := uint64(math.Round(float64(hyperloglog.Registers) * math.Log(float64(hyperloglog.Registers)/float64(zeros))))
		if got := h.Count(); got != want {
			t.Fatalf("occupied %d: linear count %d want %d", occupied, got, want)
		}
	}
}

func TestPhase28HLLPartitionIdentityAndEstimate(t *testing.T) {
	const n = 20000
	parts := make([]*hyperloglog.Hll, 5)
	for i := range parts {
		parts[i] = hyperloglog.NewHll()
	}
	all := hyperloglog.NewHll()
	for i := 0; i < n; i++ {
		value := []byte(fmt.Sprintf("cardinality-%d", i))
		parts[i%len(parts)].Add(value)
		all.Add(value)
	}
	merged := hyperloglog.NewHll()
	merged.Merge(parts...)
	if !bytes.Equal(merged.Bytes(), all.Bytes()) {
		t.Fatal("HLL partition merge differs from all-in-one sketch")
	}
	if first, second := merged.Count(), merged.Count(); first != second || first < n*97/100 || first > n*103/100 {
		t.Fatalf("HLL counts %d then %d, expected deterministic estimate near %d", first, second, n)
	}
	clone := merged.Clone()
	merged.Reset()
	if merged.Count() != 0 || clone.Count() == 0 {
		t.Fatal("HLL Reset changed the clone or retained a stale count")
	}
}

func TestPhase28EmpiricalErrorBounds(t *testing.T) {
	classic := bloom.NewBloom(1000, 0.01)
	generic := bf.New(1000, 0.01, hashing.StringFunnel)
	for i := 0; i < 1000; i++ {
		value := fmt.Sprintf("present-%d", i)
		classic.Add([]byte(value))
		generic.Put(value)
	}
	classicFalse, genericFalse := 0, 0
	for i := 0; i < 5000; i++ {
		value := fmt.Sprintf("absent-%d", i)
		if classic.MayContain([]byte(value)) {
			classicFalse++
		}
		if generic.MightContain(value) {
			genericFalse++
		}
	}
	if classicFalse > 150 || genericFalse > 150 {
		t.Fatalf("false-positive rates exceed 3%%: classic=%d generic=%d", classicFalse, genericFalse)
	}
	if math.Abs(classic.ExpectedFPP()-math.Pow(classic.Saturation(), float64(classic.HashCount()))) > 1e-15 {
		t.Fatal("classic ExpectedFPP differs from saturation^hashes")
	}
	if math.Abs(generic.ExpectedFPP()-math.Pow(generic.Saturation(), float64(generic.HashCount()))) > 1e-15 {
		t.Fatal("generic ExpectedFPP differs from saturation^hashes")
	}
}
