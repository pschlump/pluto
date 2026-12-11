/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package dafny_test

import (
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/pschlump/pluto/bitmap"
	"github.com/pschlump/pluto/crc"
	"github.com/pschlump/pluto/hashing"
	"github.com/pschlump/pluto/internal/murmur3"
	"github.com/pschlump/pluto/math_util"
)

// Phase 8's Dafny models (crc.dfy, hashing.dfy, bitmap.dfy, math_util.dfy)
// against the Go
// packages they model.  The driver is built once and run once per
// operation; the batch modes cover every buffer of a given small length in
// one run.

var (
	p8Once   sync.Once
	p8Bin    string
	p8Prefix []string
	p8Err    error
)

func buildPhase8Driver(t *testing.T) (string, []string) {
	t.Helper()
	p8Once.Do(func() {
		if built := os.Getenv(p8DriverOverride); built != "" {
			dotnetBin, err := exec.LookPath("dotnet")
			if err != nil {
				dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
			}
			p8Bin = dotnetBin
			p8Prefix = []string{built}
			return
		}
		dafnyBin, err := exec.LookPath("dafny")
		if err != nil {
			p8Err = err
			return
		}
		tmp, err := os.MkdirTemp("", "pluto-dafny-p8-*")
		if err != nil {
			p8Err = err
			return
		}
		outBase := filepath.Join(tmp, "phase8_driver")
		cmd := exec.Command(dafnyBin, "build", "--no-verify", "--target:cs", "-o", outBase, "phase8_driver.dfy")
		if out, err := cmd.CombinedOutput(); err != nil {
			p8Err = fmt.Errorf("dafny build --target:cs phase8_driver.dfy failed: %w\n%s", err, out)
			return
		}
		if _, err := os.Stat(outBase + ".dll"); err == nil {
			dotnetBin, err := exec.LookPath("dotnet")
			if err != nil {
				dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
			}
			p8Bin = dotnetBin
			p8Prefix = []string{outBase + ".dll"}
			return
		}
		p8Bin = outBase
	})
	if p8Err != nil {
		if _, ok := p8Err.(*exec.Error); ok {
			t.Skipf("dafny not installed: %v", p8Err)
		}
		t.Fatal(p8Err)
	}
	return p8Bin, p8Prefix
}

// PLUTO_PHASE8_DRIVER, when set, is a driver already built (the .dll
// `dafny build --no-verify --target:cs` makes); the tests then skip the build.
// It exists for repeated runs such as the seeded-bug check.
const p8DriverOverride = "PLUTO_PHASE8_DRIVER"

// p8Run runs the driver once.
func p8Run(t *testing.T, args ...string) string {
	t.Helper()
	return p8RunMany(t, [][]string{args})[0]
}

// p8RunMany runs the driver once per argument list, several at a time, and
// returns the outputs in order.  A run that fails comes back as "ERROR: …"
// so that a test reports it where the output is compared.
func p8RunMany(t *testing.T, runs [][]string) []string {
	t.Helper()
	bin, prefix := buildPhase8Driver(t)
	out := make([]string, len(runs))
	sem := make(chan struct{}, runtime.NumCPU())
	var wg sync.WaitGroup
	for i, args := range runs {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, args []string) {
			defer wg.Done()
			defer func() { <-sem }()
			full := append(append([]string{}, prefix...), args...)
			raw, err := exec.Command(bin, full...).CombinedOutput()
			if err != nil {
				out[i] = fmt.Sprintf("ERROR: %v: %s", err, raw)
				return
			}
			out[i] = strings.TrimSpace(string(raw))
		}(i, args)
	}
	wg.Wait()
	return out
}

func p8Check(t *testing.T, what, got, want string) {
	t.Helper()
	if got == want {
		return
	}
	// Batch outputs are long: say where they first differ.
	at := 0
	for at < len(got) && at < len(want) && got[at] == want[at] {
		at++
	}
	t.Errorf("%s: driver %s, Go %s (lengths %d and %d, first difference at %d: driver %q, Go %q)",
		what, p8Short(got), p8Short(want), len(got), len(want), at, p8Window(got, at), p8Window(want, at))
}

func p8Short(s string) string {
	if len(s) > 96 {
		return strconv.Itoa(len(s)) + " chars starting " + strconv.Quote(s[:96])
	}
	return strconv.Quote(s)
}

func p8Window(s string, at int) string {
	from, to := at-24, at+24
	if from < 0 {
		from = 0
	}
	if to > len(s) {
		to = len(s)
	}
	return s[from:to]
}

// The driver's spelling of a byte string: hex, "-" for none.
func p8Hex(b []byte) string {
	if len(b) == 0 {
		return "-"
	}
	return hex.EncodeToString(b)
}

func p8U(v uint64) string {
	return strconv.FormatUint(v, 10)
}

func p8I(v int64) string {
	return strconv.FormatInt(v, 10)
}

func p8Bytes(rng *rand.Rand, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(rng.Uint32())
	}
	return b
}

// -------------------------------------------------------------------------
// CRC
// -------------------------------------------------------------------------

type p8CRCJob struct {
	crc  uint64
	data []byte
	a, b []byte // the data, split for the two-step update
}

func p8CRCJobs(rng *rand.Rand) []p8CRCJob {
	var jobs []p8CRCJob
	for n := 0; n <= 70; n++ {
		data := p8Bytes(rng, n)
		k := rng.Intn(n + 1)
		jobs = append(jobs, p8CRCJob{crc: rng.Uint64(), data: data, a: data[:k], b: data[k:]})
	}
	for n := 0; n < 24; n++ {
		length := 71 + rng.Intn(500)
		data := p8Bytes(rng, length)
		k := rng.Intn(length + 1)
		jobs = append(jobs, p8CRCJob{crc: rng.Uint64(), data: data, a: data[:k], b: data[k:]})
	}
	return jobs
}

func TestCRC32DifferentialAgainstDafny(t *testing.T) {
	rng := rand.New(rand.NewSource(8032))
	polys := []uint32{crc.IEEE, crc.Castagnoli, crc.Koopman, 0, 1, 0xFFFFFFFF}
	for i := 0; i < 6; i++ {
		polys = append(polys, rng.Uint32())
	}
	// The tables, entry by entry.
	runs := make([][]string, len(polys))
	for i, poly := range polys {
		runs[i] = []string{"crc32t", p8U(uint64(poly))}
	}
	tables := p8RunMany(t, runs)
	for i, poly := range polys {
		want := make([]string, 256)
		tab := crc.MakeTable32(poly)
		for k, e := range *tab {
			want[k] = p8U(uint64(e))
		}
		p8Check(t, fmt.Sprintf("table poly %#x", poly), tables[i], strings.Join(want, ","))
	}
	// Updates in one step and in two, and checksums.
	jobs := p8CRCJobs(rng)
	for _, poly := range polys {
		tab := crc.MakeTable32(poly)
		runs = runs[:0]
		for _, j := range jobs {
			c := p8U(uint64(uint32(j.crc)))
			p := p8U(uint64(poly))
			runs = append(runs, []string{"crc32ua", c, p, p8Hex(j.a), p8Hex(j.b)}, []string{"crc32c", p, p8Hex(j.data)})
		}
		out := p8RunMany(t, runs)
		for k, j := range jobs {
			whole := p8U(uint64(crc.Update32(uint32(j.crc), tab, j.data)))
			p8Check(t, fmt.Sprintf("update poly %#x len %d", poly, len(j.data)), out[2*k], whole+";"+whole)
			p8Check(t, fmt.Sprintf("checksum poly %#x len %d", poly, len(j.data)), out[2*k+1],
				p8U(uint64(crc.Checksum32(j.data, tab))))
		}
	}
}

func TestCRC64DifferentialAgainstDafny(t *testing.T) {
	rng := rand.New(rand.NewSource(8064))
	polys := []uint64{crc.ECMA, crc.ISO, 0, 1, 0xFFFFFFFFFFFFFFFF}
	for i := 0; i < 5; i++ {
		polys = append(polys, rng.Uint64())
	}
	runs := make([][]string, len(polys))
	for i, poly := range polys {
		runs[i] = []string{"crc64t", p8U(poly)}
	}
	tables := p8RunMany(t, runs)
	for i, poly := range polys {
		want := make([]string, 256)
		tab := crc.MakeTable64(poly)
		for k, e := range *tab {
			want[k] = p8U(e)
		}
		p8Check(t, fmt.Sprintf("table poly %#x", poly), tables[i], strings.Join(want, ","))
	}
	jobs := p8CRCJobs(rng)
	for _, poly := range polys {
		tab := crc.MakeTable64(poly)
		runs = runs[:0]
		for _, j := range jobs {
			p := p8U(poly)
			runs = append(runs, []string{"crc64ua", p8U(j.crc), p, p8Hex(j.a), p8Hex(j.b)}, []string{"crc64c", p, p8Hex(j.data)})
		}
		out := p8RunMany(t, runs)
		for k, j := range jobs {
			whole := p8U(crc.Update64(j.crc, tab, j.data))
			p8Check(t, fmt.Sprintf("update poly %#x len %d", poly, len(j.data)), out[2*k], whole+";"+whole)
			p8Check(t, fmt.Sprintf("checksum poly %#x len %d", poly, len(j.data)), out[2*k+1],
				p8U(crc.Checksum64(j.data, tab)))
		}
	}
}

// The published check values of "123456789", from the Go library and from
// the model.
func TestCRCKnownVectors(t *testing.T) {
	data := []byte("123456789")
	hexData := p8Hex(data)
	cases := []struct {
		name       string
		mode, poly string
		checksum   func() uint64
		want       uint64
	}{
		{"CRC-32/ISO-HDLC", "crc32c", p8U(uint64(crc.IEEE)), func() uint64 {
			return uint64(crc.Checksum32(data, crc.IEEETable))
		}, 0xCBF43926},
		{"CRC-32C", "crc32c", p8U(uint64(crc.Castagnoli)), func() uint64 {
			return uint64(crc.Checksum32(data, crc.CastagnoliTable))
		}, 0xE3069283},
		{"CRC-32K", "crc32c", p8U(uint64(crc.Koopman)), func() uint64 {
			return uint64(crc.Checksum32(data, crc.KoopmanTable))
		}, 0x2D3DD0AE},
		{"CRC-64/XZ", "crc64c", p8U(crc.ECMA), func() uint64 {
			return crc.Checksum64(data, crc.ECMATable)
		}, 0x995DC9BBDF1939FA},
		{"CRC-64/ISO", "crc64c", p8U(crc.ISO), func() uint64 {
			return crc.Checksum64(data, crc.ISOTable)
		}, 0xB90956C775A41001},
	}
	for _, c := range cases {
		if got := c.checksum(); got != c.want {
			t.Errorf("%s of \"123456789\": Go %#x, published %#x", c.name, got, c.want)
		}
		p8Check(t, c.name, p8Run(t, c.mode, c.poly, hexData), p8U(c.want))
	}
}

// -------------------------------------------------------------------------
// HashCode
// -------------------------------------------------------------------------

func TestHashCodeDifferentialAgainstDafny(t *testing.T) {
	rng := rand.New(rand.NewSource(8100))
	orders := []struct {
		name  string
		order hashing.ByteOrder
	}{{"l", hashing.LittleEndian}, {"b", hashing.BigEndian}}
	type job struct {
		mode  string
		order string
		data  []byte
		want  string
	}
	var jobs []job
	for _, o := range orders {
		for n := 0; n <= 24; n++ {
			data := p8Bytes(rng, n)
			if n >= 4 {
				code := hashing.NewHashCode(data, o.order)
				jobs = append(jobs,
					job{"hcu32", o.name, data, p8U(uint64(code.AsUint32()))},
					job{"hci32", o.name, data, p8I(int64(code.AsInt32()))})
			}
			if n >= 8 {
				code := hashing.NewHashCode(data, o.order)
				jobs = append(jobs,
					job{"hcu64", o.name, data, p8U(code.AsUint64())},
					job{"hci64", o.name, data, p8I(code.AsInt64())})
			}
			code := hashing.NewHashCode(data, o.order)
			jobs = append(jobs, job{"hcpad", o.name, data, p8U(code.PadToUint64())})
		}
	}
	runs := make([][]string, len(jobs))
	for i, j := range jobs {
		runs[i] = []string{j.mode, j.order, p8Hex(j.data)}
	}
	out := p8RunMany(t, runs)
	for i, j := range jobs {
		p8Check(t, fmt.Sprintf("%s %s len %d", j.mode, j.order, len(j.data)), out[i], j.want)
	}
	// The combinators: equal-length codes in either order.
	for _, o := range orders {
		for trial := 0; trial < 60; trial++ {
			width := 1 + rng.Intn(20)
			count := 1 + rng.Intn(8)
			codes := make([]hashing.HashCode, count)
			argsO := []string{"hcco", o.name, strconv.Itoa(count)}
			argsU := []string{"hccu", o.name, strconv.Itoa(count)}
			for k := range codes {
				data := p8Bytes(rng, width)
				codes[k] = hashing.NewHashCode(data, o.order)
				argsO = append(argsO, p8Hex(data))
				argsU = append(argsU, p8Hex(data))
			}
			res := p8RunMany(t, [][]string{argsO, argsU})
			p8Check(t, fmt.Sprintf("CombineOrdered %s %d×%d", o.name, count, width), res[0],
				hex.EncodeToString(hashing.CombineOrdered(codes...).Bytes()))
			p8Check(t, fmt.Sprintf("CombineUnordered %s %d×%d", o.name, count, width), res[1],
				hex.EncodeToString(hashing.CombineUnordered(codes...).Bytes()))
		}
	}
}

// -------------------------------------------------------------------------
// The hash functions
// -------------------------------------------------------------------------

// p8Function is one of the modelled hash functions: its name in the
// driver's arguments and the Go function.
type p8Function struct {
	name string
	args []string
	fn   hashing.HashFunction
}

func p8Functions(rng *rand.Rand) []p8Function {
	k0, k1 := rng.Uint64(), rng.Uint64()
	seed32, seed128 := rng.Uint32(), rng.Uint32()
	return []p8Function{
		{"m32", []string{"0"}, hashing.Murmur3_32()},
		{"m32", []string{"1"}, hashing.Murmur3_32(1)},
		{"m32", []string{p8U(uint64(seed32))}, hashing.Murmur3_32(seed32)},
		{"m128", []string{"0"}, hashing.Murmur3_128()},
		{"m128", []string{"1"}, hashing.Murmur3_128(1)},
		{"m128", []string{p8U(uint64(seed128))}, hashing.Murmur3_128(seed128)},
		{"sip", []string{"0", "0"}, hashing.SipHash24(0, 0)},
		{"sip", []string{p8U(0x0706050403020100), p8U(0x0f0e0d0c0b0a0908)}, hashing.SipHash24()},
		{"sip", []string{p8U(k0), p8U(k1)}, hashing.SipHash24(k0, k1)},
		{"farm", nil, hashing.FarmHashFingerprint64()},
		{"fp", nil, hashing.Fingerprint2011()},
	}
}

// Every length from 0 to 300 and longer ones at random: every branch of
// every primitive is reached (the 8-, 16-, 32- and 64-byte cases).
func p8Inputs(rng *rand.Rand) [][]byte {
	var in [][]byte
	for n := 0; n <= 300; n++ {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(i*7 + n/3)
		}
		in = append(in, b)
		if n%4 == 0 {
			in = append(in, p8Bytes(rng, n))
		}
	}
	for n := 0; n < 60; n++ {
		in = append(in, p8Bytes(rng, 301+rng.Intn(700)))
	}
	return in
}

func TestHashPrimitivesDifferentialAgainstDafny(t *testing.T) {
	rng := rand.New(rand.NewSource(8128))
	inputs := p8Inputs(rng)
	for _, f := range p8Functions(rng) {
		var runs [][]string
		for _, data := range inputs {
			runs = append(runs, append(append([]string{f.name}, f.args...), p8Hex(data)))
		}
		out := p8RunMany(t, runs)
		for i, data := range inputs {
			var want string
			switch f.name {
			case "m32":
				want = p8U(uint64(f.fn.HashBytes(data).AsUint32()))
			case "m128":
				h1, h2 := murmur3.Sum128(data, f.seed())
				want = p8U(h1) + ";" + p8U(h2)
				code := f.fn.HashBytes(data)
				if code.Len() != 16 || code.AsUint64() != h1 ||
					hashing.NewHashCode(code.Bytes()[8:], hashing.LittleEndian).AsUint64() != h2 {
					t.Errorf("Murmur3_128(%d) len %d: the code is not h1 then h2", f.seed(), len(data))
				}
			case "sip":
				want = p8U(f.fn.HashBytes(data).AsUint64())
			default:
				want = p8U(f.fn.HashBytes(data).AsUint64())
			}
			// The function's own code is the same value, little-endian.
			p8Check(t, fmt.Sprintf("%s %v len %d", f.name, f.args, len(data)), out[i], want)
		}
	}
}

// seed is the Murmur3 seed of a function made by p8Functions.
func (f p8Function) seed() uint32 {
	if len(f.args) == 0 {
		return 0
	}
	v, err := strconv.ParseUint(f.args[0], 10, 64)
	if err != nil || v > math.MaxUint32 {
		return 0
	}
	return uint32(v)
}

// The SipHash-2-4 reference test vectors: the first n bytes of
// 00 01 02 … under the key 00 01 … 0f, in the order the reference lists
// them (key words 0x0706050403020100 and 0x0f0e0d0c0b0a0908).
func TestSipHashReferenceVectors(t *testing.T) {
	k0, k1 := uint64(0x0706050403020100), uint64(0x0f0e0d0c0b0a0908)
	fn := hashing.SipHash24(k0, k1)
	vectors := []struct {
		n    int
		want uint64
	}{
		{0, 0x726fdb47dd0e0e31},
		{1, 0x74f839c593dc67fd},
		{2, 0x0d6c8009d9a94f5a},
		{3, 0x85676696d7fb7e2d},
		{8, 0x93f5f5799a932462},
		{15, 0xa129ca6149be45e5},
		{63, 0x958a324ceb064572},
	}
	for _, v := range vectors {
		data := make([]byte, v.n)
		for i := range data {
			data[i] = byte(i)
		}
		if got := fn.HashBytes(data).AsUint64(); got != v.want {
			t.Errorf("SipHash-2-4 of %d bytes: Go %#x, reference %#x", v.n, got, v.want)
		}
		p8Check(t, fmt.Sprintf("SipHash %d bytes", v.n), p8Run(t, "sip", p8U(k0), p8U(k1), p8Hex(data)), p8U(v.want))
	}
}

// MurmurHash3 x86 32-bit reference values: the empty string under seeds 0
// and 1 (0x514E28B7 is the published value for seed 1), and two more from
// an independent implementation of the reference algorithm (the seed
// 0x9747b28c is the one the reference's own verification code uses).
func TestMurmur3ReferenceVectors(t *testing.T) {
	vectors := []struct {
		data string
		seed uint32
		want uint32
	}{
		{"", 0, 0},
		{"", 1, 0x514E28B7},
		{"aaaa", 0x9747b28c, 0x5A97808A},
		{"123456789", 0, 0xB4FEF382},
	}
	for _, v := range vectors {
		if got := hashing.Murmur3_32(v.seed).HashBytes([]byte(v.data)).AsUint32(); got != v.want {
			t.Errorf("MurmurHash3_x86_32(%q, %#x): Go %#x, reference %#x", v.data, v.seed, got, v.want)
		}
		p8Check(t, fmt.Sprintf("MurmurHash3_x86_32(%q, %#x)", v.data, v.seed),
			p8Run(t, "m32", p8U(uint64(v.seed)), p8Hex([]byte(v.data))), p8U(uint64(v.want)))
	}
}

// A hash depends on the bytes, not on how they were put: the hasher fed
// in chunks, HashBytes of the whole, and the model agree.
func TestHasherChunkIndependenceAgainstDafny(t *testing.T) {
	rng := rand.New(rand.NewSource(8160))
	for _, f := range p8Functions(rng) {
		var runs [][]string
		var want []string
		for trial := 0; trial < 8; trial++ {
			message := p8Bytes(rng, 1+rng.Intn(200))
			chunks := []string{}
			h := f.fn.NewHasher()
			for at := 0; at < len(message); {
				end := at + 1 + rng.Intn(40)
				if end > len(message) {
					end = len(message)
				}
				h.PutBytes(message[at:end])
				chunks = append(chunks, p8Hex(message[at:end]))
				at = end
			}
			args := append(append([]string{"hash", f.name}, f.args...), strconv.Itoa(len(chunks)))
			runs = append(runs, append(args, chunks...))
			want = append(want, hex.EncodeToString(h.Hash().Bytes()))
			if string(h.Hash().Bytes()) != string(f.fn.HashBytes(message).Bytes()) {
				t.Errorf("%s: hasher output differs from HashBytes", f.name)
			}
		}
		out := p8RunMany(t, runs)
		for i := range out {
			p8Check(t, fmt.Sprintf("%s %v in chunks", f.name, f.args), out[i], want[i])
		}
	}
}

// The weight Rendezvous gives a node: the framed hash, padded.
func p8Weight(f hashing.HashFunction, key, node []byte) uint64 {
	h := f.NewHasher()
	h.PutUint64(uint64(len(key)))
	h.PutBytes(key)
	h.PutUint64(uint64(len(node)))
	h.PutBytes(node)
	return h.Hash().PadToUint64()
}

func TestRendezvousDifferentialAgainstDafny(t *testing.T) {
	rng := rand.New(rand.NewSource(8192))
	var fns []p8Function
	for _, f := range p8Functions(rng) {
		if f.name != "m32" {
			fns = append(fns, f)
		}
	}
	var runs [][]string
	type want struct{ got, what string }
	var wants []want
	check := func(what string, args []string, w string) {
		runs = append(runs, args)
		wants = append(wants, want{w, what})
	}
	for _, f := range fns {
		head := append([]string{f.name}, f.args...)
		for trial := 0; trial < 6; trial++ {
			key := p8Bytes(rng, rng.Intn(11))
			n := rng.Intn(8)
			nodes := make([][]byte, n)
			for i := range nodes {
				// Some nodes repeat: a tie is the first of them.
				nodes[i] = p8Bytes(rng, rng.Intn(7))
				if i > 0 && rng.Intn(4) == 0 {
					nodes[i] = nodes[rng.Intn(i)]
				}
			}
			nodeArgs := make([]string, n)
			for i, node := range nodes {
				nodeArgs[i] = p8Hex(node)
			}
			// Rendezvous, and RendezvousString on the same names.
			args := append(append(append([]string{"rend"}, head...), p8Hex(key), strconv.Itoa(n)), nodeArgs...)
			best := hashing.Rendezvous(key, nodes, f.fn)
			names := make([]string, n)
			for i, node := range nodes {
				names[i] = string(node)
			}
			if best != hashing.RendezvousString(string(key), names, f.fn) {
				t.Errorf("%s: RendezvousString %d, Rendezvous %d", f.name, hashing.RendezvousString(string(key), names, f.fn), best)
			}
			check(fmt.Sprintf("%s %v rend %d nodes", f.name, f.args, n), args, strconv.Itoa(best))
			// A tie goes to the first node of that weight, by the weights themselves.
			least := -1
			for i := range nodes {
				if least < 0 || p8Weight(f.fn, key, nodes[i]) > p8Weight(f.fn, key, nodes[least]) {
					least = i
				}
			}
			if best != least {
				t.Errorf("%s: Rendezvous %d, highest weight at %d", f.name, best, least)
			}
			// Adding a node.
			x := p8Bytes(rng, rng.Intn(7))
			argsApp := append(append(append([]string{"rendapp"}, head...), p8Hex(key), strconv.Itoa(n)), nodeArgs...)
			argsApp = append(argsApp, p8Hex(x))
			best = hashing.Rendezvous(key, nodes, f.fn)
			after := hashing.Rendezvous(key, append(append([][]byte{}, nodes...), x), f.fn)
			check(fmt.Sprintf("%s %v rendapp %d nodes", f.name, f.args, n), argsApp,
				strconv.Itoa(best)+";"+strconv.Itoa(after))
			// A key moves only to the new node, and only when the new node is heavier.
			moved := best != after
			if moved && (after != n || (n > 0 && p8Weight(f.fn, key, x) <= p8Weight(f.fn, key, nodes[best]))) {
				t.Errorf("%s: moved from %d to %d without the new node being heavier", f.name, best, after)
			}
			if n == 0 {
				continue
			}
			// The nodes in another order.
			perm := rng.Perm(n)
			permArgs := make([]string, n)
			moved2 := make([][]byte, n)
			for i, p := range perm {
				permArgs[i] = strconv.Itoa(p)
				moved2[i] = nodes[p]
			}
			argsPerm := append(append(append([]string{"rendperm"}, head...), p8Hex(key), strconv.Itoa(n)), permArgs...)
			argsPerm = append(argsPerm, nodeArgs...)
			b := hashing.Rendezvous(key, moved2, f.fn)
			check(fmt.Sprintf("%s %v rendperm %d nodes", f.name, f.args, n), argsPerm,
				strconv.Itoa(best)+";"+strconv.Itoa(b))
			// Same weights win; with all weights distinct, the same node.
			if p8Weight(f.fn, key, nodes[best]) != p8Weight(f.fn, key, moved2[b]) {
				t.Errorf("%s: reordered nodes picked a node of another weight", f.name)
			}
			distinct := true
			for i := range nodes {
				for j := 0; j < i; j++ {
					if p8Weight(f.fn, key, nodes[i]) == p8Weight(f.fn, key, nodes[j]) {
						distinct = false
					}
				}
			}
			if distinct && string(nodes[best]) != string(moved2[b]) {
				t.Errorf("%s: distinct weights, reordered nodes picked %q not %q", f.name, moved2[b], nodes[best])
			}
		}
	}
	out := p8RunMany(t, runs)
	for i := range out {
		p8Check(t, wants[i].what, out[i], wants[i].got)
	}
}

// -------------------------------------------------------------------------
// Bitmap
// ---------------------------------------------------------------------------

func p8Op(name string) int {
	switch name {
	case "or":
		return 1
	case "xor":
		return 2
	}
	return 0
}

func p8BitOp(name string, srcs ...[]byte) []byte {
	switch name {
	case "or":
		return bitmap.BitOpOr(srcs...)
	case "xor":
		return bitmap.BitOpXor(srcs...)
	}
	return bitmap.BitOpAnd(srcs...)
}

// What the driver prints for SetBit on buf, in one run and in a batch
// (the separators differ).
func p8SetBitEntry(buf []byte, offset uint64, bit int) string {
	return strings.ReplaceAll(p8SetBitText(buf, offset, bit), ";", ":")
}

func p8SetBitText(buf []byte, offset uint64, bit int) string {
	rv, previous, err := bitmap.SetBit(buf, offset, bit)
	code := 0
	switch {
	case errors.Is(err, bitmap.ErrBitValue):
		code = 1
	case errors.Is(err, bitmap.ErrBitOffset):
		code = 2
	case err != nil:
		// No other error is documented; the model has no code for it.
		code = 3
	}
	spelling := "n" // the driver's spelling of a nil buffer
	if rv != nil {
		spelling = hex.EncodeToString(rv)
	}
	return fmt.Sprintf("%d;%d;%s", code, previous, spelling)
}

func TestBitmapSetBitAgainstDafny(t *testing.T) {
	// Every buffer of one byte, at every offset up to a byte past it.
	for _, bit := range []int{0, 1, 2} {
		var runs [][]string
		for offset := uint64(0); offset <= 13; offset++ {
			runs = append(runs, []string{"sob", p8U(offset), strconv.Itoa(bit), "1"})
		}
		out := p8RunMany(t, runs)
		for k, offset := 0, uint64(0); offset <= 13; k, offset = k+1, offset+1 {
			want := make([]string, 256)
			buf := make([]byte, 1)
			for v := range want {
				buf[0] = byte(v)
				want[v] = p8SetBitEntry(buf, offset, bit)
			}
			p8Check(t, fmt.Sprintf("SetBit bit %d offset %d", bit, offset), out[k], strings.Join(want, ","))
		}
	}
	// Every two-byte buffer, at offsets around the byte boundary.
	for _, bit := range []int{0, 1} {
		var runs [][]string
		offsets := []uint64{0, 7, 8, 9, 15, 16, 20}
		for _, offset := range offsets {
			runs = append(runs, []string{"sob", p8U(offset), strconv.Itoa(bit), "2"})
		}
		out := p8RunMany(t, runs)
		buf := make([]byte, 2)
		for k, offset := range offsets {
			want := make([]string, 65536)
			for v := range want {
				buf[0] = byte(v)
				buf[1] = byte(v >> 8)
				want[v] = p8SetBitEntry(buf, offset, bit)
			}
			p8Check(t, fmt.Sprintf("SetBit bit %d offset %d, two bytes", bit, offset), out[k], strings.Join(want, ","))
		}
	}
	// Nil and empty buffers, and the offset bound.
	rng := rand.New(rand.NewSource(8224))
	var runs [][]string
	var want []string
	for _, offset := range []uint64{0, 1, 9, 1000} {
		for _, bit := range []int{0, 1, 7} {
			runs = append(runs, []string{"sb", "n", p8U(offset), strconv.Itoa(bit)})
			want = append(want, p8SetBitText(nil, offset, bit))
			runs = append(runs, []string{"sb", "-", p8U(offset), strconv.Itoa(bit)})
			want = append(want, p8SetBitText([]byte{}, offset, bit))
		}
	}
	// Past the offset bound.  (At exactly MaxBitOffset the write would grow the
	// buffer to 512 MiB, which the model builds byte by byte, so that one case is
	// left to the package's own tests.)
	runs = append(runs,
		[]string{"sb", "ff", p8U(uint64(bitmap.MaxBitOffset) + 1), "1"},
		[]string{"sb", "ff", p8U(uint64(bitmap.MaxBitOffset) + 8), "0"})
	want = append(want,
		p8SetBitText([]byte{0xff}, uint64(bitmap.MaxBitOffset)+1, 1),
		p8SetBitText([]byte{0xff}, uint64(bitmap.MaxBitOffset)+8, 0))
	// GetBit on random buffers, at and past the end.
	for i := 0; i < 120; i++ {
		buf := p8Bytes(rng, rng.Intn(30))
		offset := uint64(rng.Intn(8*len(buf) + 9))
		runs = append(runs, []string{"gb", p8Hex(buf), p8U(offset)})
		want = append(want, strconv.Itoa(bitmap.GetBit(buf, offset)))
	}
	// SetBit in place and growing on random buffers.
	for i := 0; i < 120; i++ {
		buf := p8Bytes(rng, rng.Intn(30))
		if rng.Intn(5) == 0 {
			buf = []byte{} // "-" is an empty buffer to the driver; nil is "n"
		}
		offset := uint64(rng.Intn(400))
		bit := rng.Intn(3)
		runs = append(runs, []string{"sb", p8Hex(buf), p8U(offset), strconv.Itoa(bit)})
		want = append(want, p8SetBitText(buf, offset, bit))
	}
	out := p8RunMany(t, runs)
	for i := range out {
		p8Check(t, fmt.Sprintf("bitmap single run %d %v", i, runs[i]), out[i], want[i])
	}
	// A buffer the driver grew is spelled like a Go one grown the same way.
	for i := 0; i < 40; i++ {
		buf := p8Bytes(rng, rng.Intn(12))
		offset := uint64(8*len(buf) + rng.Intn(20))
		grown, _, err := bitmap.SetBit(buf, offset, 1)
		if err != nil {
			t.Fatal(err)
		}
		p8Check(t, "grown buffer", p8Run(t, "gb", p8Hex(grown), p8U(offset)), "1")
		p8Check(t, "grown buffer, other bits", p8Run(t, "bc", p8Hex(grown), "0", "-1", "B"),
			p8I(bitmap.BitCount(grown, 0, -1, bitmap.ByteUnit)))
	}
}

func TestBitmapBitCountAgainstDafny(t *testing.T) {
	pairs := [][2]int64{{-1, -1}, {-2, -1}, {-1, -2}, {0, -1}, {-1, 0}, {0, 0}, {1, 1}, {0, 1}, {1, 3}, {3, 1},
		{4, 11}, {0, 7}, {7, 8}, {8, 15}, {0, 15}, {15, 16}, {0, 16}, {-9, -8}, {5, 200}, {-100, 100},
		{17, 3}, {2, -3}, {-3, 2}, {0, 2}, {1, 15}, {6, 9}, {13, 13}, {16, 16}, {14, -1}, {-8, 8}}
	// Every two-byte buffer.
	var runs [][]string
	type cfg struct {
		start, end int64
		unit       bitmap.Unit
	}
	var cfgs []cfg
	for _, p := range pairs {
		for _, u := range []bitmap.Unit{bitmap.ByteUnit, bitmap.BitUnit} {
			cfgs = append(cfgs, cfg{p[0], p[1], u})
			unit := "B"
			if u == bitmap.BitUnit {
				unit = "b"
			}
			runs = append(runs, []string{"bcb", unit, p8I(p[0]), p8I(p[1]), "2"})
		}
	}
	out := p8RunMany(t, runs)
	buf := make([]byte, 2)
	for k, c := range cfgs {
		want := make([]string, 65536)
		for v := range want {
			buf[0] = byte(v)
			buf[1] = byte(v >> 8)
			want[v] = p8I(bitmap.BitCount(buf, c.start, c.end, c.unit))
		}
		p8Check(t, fmt.Sprintf("BitCount [%d,%d] unit %d", c.start, c.end, c.unit), out[k], strings.Join(want, ","))
	}
	// Nil, empty and longer buffers.
	rng := rand.New(rand.NewSource(8256))
	runs = runs[:0]
	var want []string
	add := func(b []byte, start, end int64, unit bitmap.Unit, nilBuf bool) {
		text := "B"
		if unit == bitmap.BitUnit {
			text = "b"
		}
		spelling := p8Hex(b)
		if nilBuf {
			spelling = "n"
		}
		runs = append(runs, []string{"bc", spelling, p8I(start), p8I(end), text})
		var goBuf []byte
		if !nilBuf {
			goBuf = b
		}
		want = append(want, p8I(bitmap.BitCount(goBuf, start, end, unit)))
	}
	for _, p := range pairs {
		add(nil, p[0], p[1], bitmap.ByteUnit, true)
		add(nil, p[0], p[1], bitmap.BitUnit, true)
		add(nil, p[0], p[1], bitmap.ByteUnit, false)
		add(nil, p[0], p[1], bitmap.BitUnit, false)
	}
	for i := 0; i < 200; i++ {
		b := p8Bytes(rng, 1+rng.Intn(80))
		// Long runs of one value exercise the word-wise loops.
		if rng.Intn(2) == 0 {
			value := []byte{0x00, 0xFF, 0x0F, 0xF0}[rng.Intn(4)]
			for j := range b {
				b[j] = value
			}
			for j := 0; j < 1+rng.Intn(6); j++ {
				b[rng.Intn(len(b))] = byte(rng.Uint32())
			}
		}
		start := int64(rng.Intn(8*len(b)+20)) - 10
		end := int64(rng.Intn(8*len(b)+20)) - 10
		unit := bitmap.Unit(rng.Intn(2))
		add(b, start, end, unit, false)
	}
	out = p8RunMany(t, runs)
	for i := range out {
		p8Check(t, fmt.Sprintf("BitCount single run %d %v", i, runs[i]), out[i], want[i])
	}
}

func TestBitmapBitPosAgainstDafny(t *testing.T) {
	pairs := [][2]int64{{-1, -1}, {-2, -1}, {-1, -2}, {0, -1}, {-1, 0}, {0, 0}, {1, 1}, {0, 1}, {1, 3}, {3, 1},
		{4, 11}, {0, 7}, {7, 8}, {0, 15}, {15, 16}, {-9, -8}, {5, 200}, {17, 3}, {0, 2}, {1, 15}}
	// Every two-byte buffer.
	type cfg struct {
		bit        int
		start, end int64
		unit       bitmap.Unit
		endGiven   bool
	}
	var runs [][]string
	var cfgs []cfg
	for _, bit := range []int{0, 1} {
		for _, p := range pairs {
			for _, u := range []bitmap.Unit{bitmap.ByteUnit, bitmap.BitUnit} {
				for _, given := range []bool{false, true} {
					cfgs = append(cfgs, cfg{bit, p[0], p[1], u, given})
					unit, end := "B", "n"
					if u == bitmap.BitUnit {
						unit = "b"
					}
					if given {
						end = "e"
					}
					runs = append(runs, []string{"bpb", strconv.Itoa(bit), p8I(p[0]), p8I(p[1]), unit, end, "2"})
				}
			}
		}
	}
	out := p8RunMany(t, runs)
	buf := make([]byte, 2)
	for k, c := range cfgs {
		want := make([]string, 65536)
		for v := range want {
			buf[0] = byte(v)
			buf[1] = byte(v >> 8)
			pos, found := bitmap.BitPos(buf, c.bit, c.start, c.end, c.unit, c.endGiven)
			if found {
				want[v] = p8I(pos)
			} else {
				want[v] = "_"
			}
		}
		p8Check(t, fmt.Sprintf("BitPos bit %d [%d,%d] unit %d endGiven %v", c.bit, c.start, c.end, c.unit, c.endGiven),
			out[k], strings.Join(want, ","))
	}
	// Nil, empty and longer buffers.
	rng := rand.New(rand.NewSource(8288))
	runs = runs[:0]
	var want []string
	for _, bit := range []int{0, 1} {
		for _, p := range pairs {
			for _, spelling := range []string{"n", "-"} {
				for _, u := range []bitmap.Unit{bitmap.ByteUnit, bitmap.BitUnit} {
					for _, given := range []bool{false, true} {
						var goBuf []byte
						if spelling == "-" {
							goBuf = []byte{}
						}
						unit, end := "B", "n"
						if u == bitmap.BitUnit {
							unit = "b"
						}
						if given {
							end = "e"
						}
						args := []string{"bp", spelling, strconv.Itoa(bit), p8I(p[0]), p8I(p[1]), unit, end}
						pos, found := bitmap.BitPos(goBuf, bit, p[0], p[1], u, given)
						text := "_"
						if found {
							text = p8I(pos)
						}
						runs = append(runs, args)
						want = append(want, text)
					}
				}
			}
		}
	}
	for i := 0; i < 260; i++ {
		b := p8Bytes(rng, 1+rng.Intn(80))
		if rng.Intn(2) == 0 {
			value := []byte{0x00, 0xFF, 0x0F, 0xF0}[rng.Intn(4)]
			for j := range b {
				b[j] = value
			}
			for j := 0; j < 1+rng.Intn(6); j++ {
				b[rng.Intn(len(b))] = byte(rng.Uint32())
			}
		}
		bit := rng.Intn(2)
		start := int64(rng.Intn(8*len(b)+20)) - 10
		end := int64(rng.Intn(8*len(b)+20)) - 10
		unit := bitmap.Unit(rng.Intn(2))
		given := rng.Intn(2) == 0
		unitText, endText := "B", "n"
		if unit == bitmap.BitUnit {
			unitText = "b"
		}
		if given {
			endText = "e"
		}
		pos, found := bitmap.BitPos(b, bit, start, end, unit, given)
		text := "_"
		if found {
			text = p8I(pos)
		}
		runs = append(runs, []string{"bp", p8Hex(b), strconv.Itoa(bit), p8I(start), p8I(end), unitText, endText})
		want = append(want, text)
	}
	out = p8RunMany(t, runs)
	for i := range out {
		p8Check(t, fmt.Sprintf("BitPos single run %d %v", i, runs[i]), out[i], want[i])
	}
}

func TestBitmapBitOpAgainstDafny(t *testing.T) {
	// Every pair of one-byte sources.
	for _, name := range []string{"and", "or", "xor"} {
		{
			lens := [2]int{1, 1}
			out := p8Run(t, "bob", name, strconv.Itoa(lens[0]), strconv.Itoa(lens[1]))
			var want []string
			for a := 0; a < 1<<(8*lens[0]); a++ {
				for b := 0; b < 1<<(8*lens[1]); b++ {
					want = append(want, hex.EncodeToString(p8BitOp(name, p8LE(a, lens[0]), p8LE(b, lens[1]))))
				}
			}
			p8Check(t, fmt.Sprintf("BitOp %s %d,%d", name, lens[0], lens[1]), out, strings.Join(want, ","))
		}
	}
	// Longer and more sources, in every length around the word boundary;
	// nil and empty sources; NOT.
	rng := rand.New(rand.NewSource(8320))
	var runs [][]string
	var want []string
	for i := 0; i < 400; i++ {
		count := 1 + rng.Intn(5)
		if rng.Intn(8) == 0 {
			count = 0
		}
		srcs := make([][]byte, count)
		args := []string{"", "", strconv.Itoa(count)}
		for k := range srcs {
			n := rng.Intn(4)*8 + rng.Intn(4)
			srcs[k] = p8Bytes(rng, n)
			if rng.Intn(6) == 0 {
				srcs[k] = nil
			}
			args = append(args, p8Hex(srcs[k]))
		}
		name := []string{"and", "or", "xor"}[rng.Intn(3)]
		args[0], args[1] = "bo", name
		runs = append(runs, args)
		want = append(want, hex.EncodeToString(p8BitOp(name, srcs...)))
	}
	for i := 0; i < 200; i++ {
		src := p8Bytes(rng, rng.Intn(41))
		runs = append(runs, []string{"bon", p8Hex(src)})
		want = append(want, hex.EncodeToString(bitmap.BitOpNot(src)))
	}
	runs = append(runs, []string{"bon", "n"}, []string{"bon", "-"})
	want = append(want, "", "")
	out := p8RunMany(t, runs)
	for i := range out {
		p8Check(t, fmt.Sprintf("BitOp single run %d %v", i, runs[i]), out[i], want[i])
	}
}

// p8LE is the buffer of len bytes holding v, least significant byte first.
func p8LE(v, length int) []byte {
	b := make([]byte, length)
	for i := range b {
		b[i] = byte(v >> (8 * i))
	}
	return b
}

// -------------------------------------------------------------------------
// math_util
// -------------------------------------------------------------------------

type p8Integer interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

// p8Decimal is a value of a kind as the driver reads it: its mathematical
// value in decimal.
func p8Decimal[T p8Integer](v T) string {
	switch x := any(v).(type) {
	case int8:
		return strconv.FormatInt(int64(x), 10)
	case int16:
		return strconv.FormatInt(int64(x), 10)
	case int32:
		return strconv.FormatInt(int64(x), 10)
	case int64:
		return strconv.FormatInt(x, 10)
	case uint8:
		return strconv.FormatUint(uint64(x), 10)
	case uint16:
		return strconv.FormatUint(uint64(x), 10)
	case uint32:
		return strconv.FormatUint(uint64(x), 10)
	case uint64:
		return strconv.FormatUint(x, 10)
	}
	panic("unreachable")
}

func p8Flag(ok bool) string {
	if ok {
		return "1"
	}
	return "0"
}

// p8CastI and p8CastU are the given values as values of a kind (a
// conversion of a variable, so that any integer becomes any kind).
func p8CastI[T p8Integer](values ...int64) []T {
	out := make([]T, len(values))
	for i, value := range values {
		out[i] = T(value)
	}
	return out
}

func p8CastU[T p8Integer](values ...uint64) []T {
	out := make([]T, len(values))
	for i, value := range values {
		out[i] = T(value)
	}
	return out
}

// p8Boundaries are the values of a kind at which the overflow tests turn.
func p8Boundaries[T p8Integer]() []T {
	var zero T
	switch any(zero).(type) {
	case int8:
		return p8CastI[T](0, 1, 2, 3, 127, 126, -1, -2, -128, -127, 64, -64)
	case int16:
		return p8CastI[T](0, 1, 2, 3, 32767, 32766, -1, -2, -32768, -32767, 16384, -16384)
	case int32:
		return p8CastI[T](0, 1, 2, 3, 2147483647, 2147483646, -1, -2, -2147483648, -2147483647, 1073741824,
			-1073741824)
	case int64:
		return p8CastI[T](0, 1, 2, 3, 9223372036854775807, 9223372036854775806, -1, -2, -9223372036854775808,
			-9223372036854775807, 4611686018427387904, -4611686018427387904)
	case uint8:
		return p8CastU[T](0, 1, 2, 3, 255, 254, 128, 127, 129, 64, 17, 240)
	case uint16:
		return p8CastU[T](0, 1, 2, 3, 65535, 65534, 32768, 32767, 32769, 16384, 4097, 65280)
	case uint32:
		return p8CastU[T](0, 1, 2, 3, 4294967295, 4294967294, 2147483648, 2147483647, 2147483649, 1073741824,
			268435457, 4294901760)
	}
	return p8CastU[T](0, 1, 2, 3, 18446744073709551615, 18446744073709551614, 9223372036854775808,
		9223372036854775807, 9223372036854775809, 4611686018427387904, 1099511627777,
		18446744073709551615-65535)
}

func p8RandomOf[T p8Integer](rng *rand.Rand) T {
	return T(rng.Uint64())
}

// allOnes is -1 of a kind: every bit set, the value Go's ^T(0) makes.
func allOnes[T p8Integer](of T) T {
	return of - of - 1
}

// Every binary operation of the model against Go's, on every pair of the
// boundary values of a kind and on random pairs.
func p8CheckKind[T p8Integer](t *testing.T, name string, rng *rand.Rand) {
	t.Helper()
	type pair struct{ a, b T }
	var pairs []pair
	for _, a := range p8Boundaries[T]() {
		for _, b := range p8Boundaries[T]() {
			pairs = append(pairs, pair{a, b})
		}
	}
	for i := 0; i < 30; i++ {
		// Products that are near the bound are the interesting ones.
		a, b := p8RandomOf[T](rng), p8RandomOf[T](rng)
		pairs = append(pairs, pair{a, b}, pair{max(a, b), 2}, pair{a, 1}, pair{min(a, b), allOnes(a)})
	}
	var runs [][]string
	var want []string
	for _, p := range pairs {
		a, b := p8Decimal(p.a), p8Decimal(p.b)
		outcome := func(r T, ok bool) string { return p8Decimal(r) + ";" + p8Flag(ok) }
		r, ok := math_util.CheckedAdd(p.a, p.b)
		s, ok2 := math_util.CheckedSubtract(p.a, p.b)
		m, ok3 := math_util.CheckedMultiply(p.a, p.b)
		g, err := math_util.GCD(p.a, p.b)
		d, derr := math_util.Modulo(p.a, p.b)
		code := 0
		switch {
		case errors.Is(derr, math_util.ErrDivideByZero):
			code = 1
		case errors.Is(derr, math_util.ErrNegative):
			code = 2
		}
		// One driver run answers all eight (muall), ";"-separated.
		answers := []string{
			outcome(r, ok), outcome(s, ok2), outcome(m, ok3),
			p8Decimal(math_util.SaturatingAdd(p.a, p.b)), p8Decimal(math_util.SaturatingSubtract(p.a, p.b)),
			p8Decimal(math_util.SaturatingMultiply(p.a, p.b)), outcome(g, err == nil),
			strconv.Itoa(code) + ";" + p8Decimal(d),
		}
		runs = append(runs, []string{"muall", name, a, b})
		want = append(want, strings.Join(answers, ";"))
	}
	out := p8RunMany(t, runs)
	for i := range out {
		p8Check(t, fmt.Sprintf("math_util %s (%s %s %s)", runs[i][0], runs[i][1], runs[i][2], runs[i][3]),
			out[i], want[i])
	}
}

// Every conversion between two kinds, on the source kind's boundary values
// and on random ones.
func p8CheckConvert[To, From p8Integer](t *testing.T, toName, fromName string, rng *rand.Rand) {
	t.Helper()
	var values []From
	values = append(values, p8Boundaries[From]()...)
	for i := 0; i < 8; i++ {
		values = append(values, p8RandomOf[From](rng))
	}
	var runs [][]string
	var want []string
	for _, v := range values {
		r, ok := math_util.CheckedConvert[To](v)
		s := math_util.SaturatingConvert[To](v)
		text := p8Decimal(v)
		runs = append(runs, []string{"muboth", toName, fromName, text})
		want = append(want, p8Decimal(r)+";"+p8Flag(ok)+";"+p8Decimal(s))
	}
	out := p8RunMany(t, runs)
	for i := range out {
		p8Check(t, fmt.Sprintf("math_util %s (%v)", runs[i][0], runs[i][1:]), out[i], want[i])
	}
}

func TestMathUtilCheckedAndSaturatingAgainstDafny(t *testing.T) {
	cases := []struct {
		name string
		run  func(t *testing.T, rng *rand.Rand)
	}{
		{"i8", func(t *testing.T, rng *rand.Rand) { p8CheckKind[int8](t, "i8", rng) }},
		{"i16", func(t *testing.T, rng *rand.Rand) { p8CheckKind[int16](t, "i16", rng) }},
		{"i32", func(t *testing.T, rng *rand.Rand) { p8CheckKind[int32](t, "i32", rng) }},
		{"i64", func(t *testing.T, rng *rand.Rand) { p8CheckKind[int64](t, "i64", rng) }},
		{"u8", func(t *testing.T, rng *rand.Rand) { p8CheckKind[uint8](t, "u8", rng) }},
		{"u16", func(t *testing.T, rng *rand.Rand) { p8CheckKind[uint16](t, "u16", rng) }},
		{"u32", func(t *testing.T, rng *rand.Rand) { p8CheckKind[uint32](t, "u32", rng) }},
		{"u64", func(t *testing.T, rng *rand.Rand) { p8CheckKind[uint64](t, "u64", rng) }},
	}
	for _, c := range cases {
		rng := rand.New(rand.NewSource(8400))
		c.run(t, rng)
	}
}

func TestMathUtilConvertAgainstDafny(t *testing.T) {
	rng := rand.New(rand.NewSource(8432))
	p8CheckConvert[int8, int8](t, "i8", "i8", rng)
	p8CheckConvert[int8, int16](t, "i8", "i16", rng)
	p8CheckConvert[int8, int32](t, "i8", "i32", rng)
	p8CheckConvert[int8, int64](t, "i8", "i64", rng)
	p8CheckConvert[int8, uint8](t, "i8", "u8", rng)
	p8CheckConvert[int8, uint16](t, "i8", "u16", rng)
	p8CheckConvert[int8, uint32](t, "i8", "u32", rng)
	p8CheckConvert[int8, uint64](t, "i8", "u64", rng)
	p8CheckConvert[int16, int8](t, "i16", "i8", rng)
	p8CheckConvert[int16, int16](t, "i16", "i16", rng)
	p8CheckConvert[int16, int32](t, "i16", "i32", rng)
	p8CheckConvert[int16, int64](t, "i16", "i64", rng)
	p8CheckConvert[int16, uint8](t, "i16", "u8", rng)
	p8CheckConvert[int16, uint16](t, "i16", "u16", rng)
	p8CheckConvert[int16, uint32](t, "i16", "u32", rng)
	p8CheckConvert[int16, uint64](t, "i16", "u64", rng)
	p8CheckConvert[int32, int8](t, "i32", "i8", rng)
	p8CheckConvert[int32, int16](t, "i32", "i16", rng)
	p8CheckConvert[int32, int32](t, "i32", "i32", rng)
	p8CheckConvert[int32, int64](t, "i32", "i64", rng)
	p8CheckConvert[int32, uint8](t, "i32", "u8", rng)
	p8CheckConvert[int32, uint16](t, "i32", "u16", rng)
	p8CheckConvert[int32, uint32](t, "i32", "u32", rng)
	p8CheckConvert[int32, uint64](t, "i32", "u64", rng)
	p8CheckConvert[int64, int8](t, "i64", "i8", rng)
	p8CheckConvert[int64, int16](t, "i64", "i16", rng)
	p8CheckConvert[int64, int32](t, "i64", "i32", rng)
	p8CheckConvert[int64, int64](t, "i64", "i64", rng)
	p8CheckConvert[int64, uint8](t, "i64", "u8", rng)
	p8CheckConvert[int64, uint16](t, "i64", "u16", rng)
	p8CheckConvert[int64, uint32](t, "i64", "u32", rng)
	p8CheckConvert[int64, uint64](t, "i64", "u64", rng)
	p8CheckConvert[uint8, int8](t, "u8", "i8", rng)
	p8CheckConvert[uint8, int16](t, "u8", "i16", rng)
	p8CheckConvert[uint8, int32](t, "u8", "i32", rng)
	p8CheckConvert[uint8, int64](t, "u8", "i64", rng)
	p8CheckConvert[uint8, uint8](t, "u8", "u8", rng)
	p8CheckConvert[uint8, uint16](t, "u8", "u16", rng)
	p8CheckConvert[uint8, uint32](t, "u8", "u32", rng)
	p8CheckConvert[uint8, uint64](t, "u8", "u64", rng)
	p8CheckConvert[uint16, int8](t, "u16", "i8", rng)
	p8CheckConvert[uint16, int16](t, "u16", "i16", rng)
	p8CheckConvert[uint16, int32](t, "u16", "i32", rng)
	p8CheckConvert[uint16, int64](t, "u16", "i64", rng)
	p8CheckConvert[uint16, uint8](t, "u16", "u8", rng)
	p8CheckConvert[uint16, uint16](t, "u16", "u16", rng)
	p8CheckConvert[uint16, uint32](t, "u16", "u32", rng)
	p8CheckConvert[uint16, uint64](t, "u16", "u64", rng)
	p8CheckConvert[uint32, int8](t, "u32", "i8", rng)
	p8CheckConvert[uint32, int16](t, "u32", "i16", rng)
	p8CheckConvert[uint32, int32](t, "u32", "i32", rng)
	p8CheckConvert[uint32, int64](t, "u32", "i64", rng)
	p8CheckConvert[uint32, uint8](t, "u32", "u8", rng)
	p8CheckConvert[uint32, uint16](t, "u32", "u16", rng)
	p8CheckConvert[uint32, uint32](t, "u32", "u32", rng)
	p8CheckConvert[uint32, uint64](t, "u32", "u64", rng)
	p8CheckConvert[uint64, int8](t, "u64", "i8", rng)
	p8CheckConvert[uint64, int16](t, "u64", "i16", rng)
	p8CheckConvert[uint64, int32](t, "u64", "i32", rng)
	p8CheckConvert[uint64, int64](t, "u64", "i64", rng)
	p8CheckConvert[uint64, uint8](t, "u64", "u8", rng)
	p8CheckConvert[uint64, uint16](t, "u64", "u16", rng)
	p8CheckConvert[uint64, uint32](t, "u64", "u32", rng)
	p8CheckConvert[uint64, uint64](t, "u64", "u64", rng)
}
