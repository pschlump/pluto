/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package dafny_test

import (
	"errors"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pschlump/pluto/quicklist"
	"github.com/pschlump/pluto/stream"
)

var (
	p3Once   sync.Once
	p3Bin    string
	p3Prefix []string
	p3Err    error
)

func buildPhase3Driver(t *testing.T) (string, []string) {
	t.Helper()
	p3Once.Do(func() {
		dafnyBin, err := exec.LookPath("dafny")
		if err != nil {
			p3Err = err
			return
		}
		tmp, err := os.MkdirTemp("", "pluto-dafny-p3-*")
		if err != nil {
			p3Err = err
			return
		}
		outBase := filepath.Join(tmp, "phase3_driver")
		cmd := exec.Command(dafnyBin, "build", "--no-verify", "--target:cs", "-o", outBase, "phase3_driver.dfy")
		if out, err := cmd.CombinedOutput(); err != nil {
			p3Err = fmt.Errorf("dafny build --target:cs phase3_driver.dfy failed: %w\n%s", err, out)
			return
		}
		if _, err := os.Stat(outBase + ".dll"); err == nil {
			dotnetBin, err := exec.LookPath("dotnet")
			if err != nil {
				dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
			}
			p3Bin = dotnetBin
			p3Prefix = []string{outBase + ".dll"}
			return
		}
		p3Bin = outBase
	})
	if p3Err != nil {
		if _, ok := p3Err.(*exec.Error); ok {
			t.Skipf("dafny not installed: %v", p3Err)
		}
		t.Fatal(p3Err)
	}
	return p3Bin, p3Prefix
}

func TestQuickListDifferentialAgainstDafny(t *testing.T) {
	bin, prefix := buildPhase3Driver(t)

	for _, fill := range []int{1, 2, 3, 5, 8} {
		rng := rand.New(rand.NewSource(int64(42 + fill)))
		q := quicklist.NewQuickList(quicklist.WithSegmentFill[int](fill))
		args := []string{"ql", strconv.Itoa(fill)}
		var goTrace strings.Builder
		emit := func(line string) {
			goTrace.WriteString(line)
			goTrace.WriteByte('\n')
		}

		for step := 0; step < 220; step++ {
			switch r := rng.Intn(14); {
			case r < 2:
				v := rng.Intn(40) - 20
				q.PushHead(v)
				args = append(args, "PH", strconv.Itoa(v))
			case r < 4:
				v := rng.Intn(40) - 20
				q.PushTail(v)
				args = append(args, "PT", strconv.Itoa(v))
			case r == 4:
				v, ok := q.PopHead()
				args = append(args, "OH")
				emit(fmt.Sprintf("OH:%d:%d", v, boolInt(ok)))
			case r == 5:
				v, ok := q.PopTail()
				args = append(args, "OT")
				emit(fmt.Sprintf("OT:%d:%d", v, boolInt(ok)))
			case r == 6:
				v, ok := q.PeekHead()
				args = append(args, "KH")
				emit(fmt.Sprintf("KH:%d:%d", v, boolInt(ok)))
				vt, okt := q.PeekTail()
				args = append(args, "KT")
				emit(fmt.Sprintf("KT:%d:%d", vt, boolInt(okt)))
			case r == 7:
				idx := rng.Intn(q.Len()*2+4) - q.Len() - 2
				v, ok := q.At(idx)
				args = append(args, "A", strconv.Itoa(idx))
				emit(fmt.Sprintf("A:%d:%d", v, boolInt(ok)))
			case r == 8:
				idx := rng.Intn(q.Len()*2+4) - q.Len() - 2
				v := rng.Intn(40) - 20
				ok := q.Set(idx, v)
				args = append(args, "E", strconv.Itoa(idx), strconv.Itoa(v))
				emit(fmt.Sprintf("E:%d", boolInt(ok)))
			case r == 9:
				idx := rng.Intn(q.Len()*2+4) - q.Len() - 2
				v := rng.Intn(40) - 20
				ok := q.InsertBefore(idx, v)
				args = append(args, "IB", strconv.Itoa(idx), strconv.Itoa(v))
				emit(fmt.Sprintf("IB:%d", boolInt(ok)))
			case r == 10:
				idx := rng.Intn(q.Len()*2+4) - q.Len() - 2
				v := rng.Intn(40) - 20
				ok := q.InsertAfter(idx, v)
				args = append(args, "IA", strconv.Itoa(idx), strconv.Itoa(v))
				emit(fmt.Sprintf("IA:%d", boolInt(ok)))
			case r == 11:
				idx := rng.Intn(q.Len()*2+4) - q.Len() - 2
				ok := q.Delete(idx)
				args = append(args, "D", strconv.Itoa(idx))
				emit(fmt.Sprintf("D:%d", boolInt(ok)))
			case r == 12:
				s := rng.Intn(q.Len()*2+4) - q.Len() - 2
				e := rng.Intn(q.Len()*2+4) - q.Len() - 2
				if step%2 == 0 {
					n := q.DeleteRange(s, e)
					args = append(args, "DR", strconv.Itoa(s), strconv.Itoa(e))
					emit(fmt.Sprintf("DR:%d", n))
				} else {
					q.Trim(s, e)
					args = append(args, "TR", strconv.Itoa(s), strconv.Itoa(e))
				}
			default:
				v, ok := quicklist.MoveHeadToTail(q, q)
				args = append(args, "M")
				emit(fmt.Sprintf("M:%d:%d", v, boolInt(ok)))
			}
			if step%10 == 0 || step == 219 {
				args = append(args, "S")
				emit("S:" + formatInts(q.Slice()))
			}
		}

		compareTraces(t, fmt.Sprintf("quicklist(fill=%d)", fill),
			strings.TrimSpace(goTrace.String()), runDriver(t, bin, prefix, args))
	}
}

func formatStreamEntries(es []stream.Entry) string {
	parts := make([]string, len(es))
	for i, e := range es {
		val := "0"
		if len(e.Fields) > 0 {
			val = e.Fields[0][1]
		}
		parts[i] = fmt.Sprintf("%d-%d=%s", e.ID.Ms, e.ID.Seq, val)
	}
	return strings.Join(parts, ",")
}

func formatStreamIDs(ids []stream.ID) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = fmt.Sprintf("%d-%d", id.Ms, id.Seq)
	}
	return strings.Join(parts, ",")
}

func TestStreamDifferentialAgainstDafny(t *testing.T) {
	bin, prefix := buildPhase3Driver(t)

	var st stream.Stream
	args := []string{"stream"}
	var goTrace strings.Builder
	emit := func(line string) {
		goTrace.WriteString(line)
		goTrace.WriteByte('\n')
	}

	rng := rand.New(rand.NewSource(42))
	groups := []string{"g1", "g2"}
	consumers := []string{"c1", "c2", "c3"}
	var knownIDs []stream.ID

	addErrCode := func(err error) int {
		if err == nil {
			return 0
		}
		if errors.Is(err, stream.ErrIDTooSmall) {
			return 1
		}
		return 2
	}

	// Reject 0-0 explicitly on empty stream, then create g1.
	{
		id, err := st.Add(stream.ID{Ms: 0, Seq: 0}, [][2]string{{"v", "0"}})
		args = append(args, "AD", "0", "0", "0")
		emit(fmt.Sprintf("AD:%d-%d:%d", id.Ms, id.Seq, addErrCode(err)))

		ok := st.CreateGroup("g1", stream.MinID) == nil
		args = append(args, "CG", "g1", "0", "0")
		emit(fmt.Sprintf("CG:%d", boolInt(ok)))
	}

	curMs := uint64(1)
	for step := 0; step < 260; step++ {
		switch r := rng.Intn(14); {
		case r < 4: // Add via AutoSeq (sometimes same ms, sometimes advancing)
			if rng.Intn(3) == 0 {
				curMs++
			}
			val := rng.Intn(100)
			id, err := st.Add(stream.ID{Ms: curMs, Seq: stream.AutoSeq}, [][2]string{{"v", strconv.Itoa(val)}})
			args = append(args, "AX", strconv.FormatUint(curMs, 10), strconv.Itoa(val))
			emit(fmt.Sprintf("AX:%d-%d:%d", id.Ms, id.Seq, addErrCode(err)))
			if err == nil {
				knownIDs = append(knownIDs, id)
			}
		case r == 4: // Explicit Add (sometimes too small, sometimes valid)
			ms := curMs
			if rng.Intn(2) == 0 {
				ms++
				curMs = ms
			}
			sq := uint64(rng.Intn(4))
			val := rng.Intn(100)
			id, err := st.Add(stream.ID{Ms: ms, Seq: sq}, [][2]string{{"v", strconv.Itoa(val)}})
			args = append(args, "AD", strconv.FormatUint(ms, 10), strconv.FormatUint(sq, 10), strconv.Itoa(val))
			emit(fmt.Sprintf("AD:%d-%d:%d", id.Ms, id.Seq, addErrCode(err)))
			if err == nil {
				knownIDs = append(knownIDs, id)
			}
		case r == 5: // Range + RevRange
			sMs := uint64(rng.Intn(int(curMs) + 2))
			eMs := uint64(rng.Intn(int(curMs) + 2))
			cnt := rng.Intn(5) - 1
			var rg []stream.Entry
			for e := range st.Range(stream.ID{Ms: sMs, Seq: 0}, stream.ID{Ms: eMs, Seq: 100}, cnt) {
				rg = append(rg, e)
			}
			args = append(args, "RG", strconv.FormatUint(sMs, 10), "0", strconv.FormatUint(eMs, 10), "100", strconv.Itoa(cnt))
			emit("RG:" + formatStreamEntries(rg))

			var rr []stream.Entry
			for e := range st.RevRange(stream.ID{Ms: eMs, Seq: 100}, stream.ID{Ms: sMs, Seq: 0}, cnt) {
				rr = append(rr, e)
			}
			args = append(args, "RR", strconv.FormatUint(eMs, 10), "100", strconv.FormatUint(sMs, 10), "0", strconv.Itoa(cnt))
			emit("RR:" + formatStreamEntries(rr))
		case r == 6: // Delete an entry (leaves PEL intact!)
			id := stream.ID{Ms: uint64(rng.Intn(int(curMs) + 2)), Seq: uint64(rng.Intn(3))}
			if len(knownIDs) > 0 && rng.Intn(2) == 0 {
				id = knownIDs[rng.Intn(len(knownIDs))]
			}
			ok := st.Delete(id)
			args = append(args, "DL", strconv.FormatUint(id.Ms, 10), strconv.FormatUint(id.Seq, 10))
			emit(fmt.Sprintf("DL:%d", boolInt(ok)))
		case r == 7: // TrimMaxLen or TrimMinID
			if step%2 == 0 {
				maxLen := rng.Intn(10) - 1
				n := st.TrimMaxLen(maxLen)
				args = append(args, "TM", strconv.Itoa(maxLen))
				emit(fmt.Sprintf("TM:%d", n))
			} else {
				ms := uint64(rng.Intn(int(curMs) + 2))
				n := st.TrimMinID(stream.ID{Ms: ms, Seq: 0})
				args = append(args, "TI", strconv.FormatUint(ms, 10), "0")
				emit(fmt.Sprintf("TI:%d", n))
			}
		case r == 8: // CreateGroup / DestroyGroup / GroupSetID
			g := groups[rng.Intn(len(groups))]
			switch rng.Intn(3) {
			case 0:
				ok := st.CreateGroup(g, stream.MinID) == nil
				args = append(args, "CG", g, "0", "0")
				emit(fmt.Sprintf("CG:%d", boolInt(ok)))
			case 1:
				n := st.DestroyGroup(g)
				args = append(args, "DG", g)
				emit(fmt.Sprintf("DG:%d", n))
			default:
				ms := uint64(rng.Intn(int(curMs) + 1))
				st.GroupSetID(g, stream.ID{Ms: ms, Seq: 0})
				args = append(args, "GS", g, strconv.FormatUint(ms, 10), "0")
			}
		case r < 11: // ReadGroup (">" auto vs replay floor)
			g := groups[rng.Intn(len(groups))]
			c := consumers[rng.Intn(len(consumers))]
			after := stream.MinID
			if rng.Intn(3) == 0 && len(knownIDs) > 0 {
				after = knownIDs[rng.Intn(len(knownIDs))]
			}
			cnt := rng.Intn(5) - 1
			out := st.ReadGroup(g, c, after, cnt)
			args = append(args, "RD", g, c, strconv.FormatUint(after.Ms, 10), strconv.FormatUint(after.Seq, 10), strconv.Itoa(cnt))
			emit("RD:" + formatStreamEntries(out))
		case r == 11: // Ack
			g := groups[rng.Intn(len(groups))]
			id := stream.ID{Ms: 1, Seq: 0}
			if len(knownIDs) > 0 {
				id = knownIDs[rng.Intn(len(knownIDs))]
			}
			n := st.Ack(g, id)
			args = append(args, "AK", g, strconv.FormatUint(id.Ms, 10), strconv.FormatUint(id.Seq, 10))
			emit(fmt.Sprintf("AK:%d", n))
		case r == 12: // Claim or AutoClaim (deterministic minIdle: 0 or 1h)
			g := groups[rng.Intn(len(groups))]
			c := consumers[rng.Intn(len(consumers))]
			idleDur := time.Duration(0)
			idleInt := 0
			if rng.Intn(3) == 0 {
				idleDur = time.Hour
				idleInt = 3600
			}
			if step%2 == 0 {
				id := stream.ID{Ms: 1, Seq: 0}
				if len(knownIDs) > 0 {
					id = knownIDs[rng.Intn(len(knownIDs))]
				}
				cl := st.Claim(g, c, idleDur, id)
				args = append(args, "CL", g, c, strconv.Itoa(idleInt), strconv.FormatUint(id.Ms, 10), strconv.FormatUint(id.Seq, 10))
				emit("CL:" + formatStreamEntries(cl))
			} else {
				start := stream.MinID
				if len(knownIDs) > 0 && rng.Intn(2) == 0 {
					start = knownIDs[rng.Intn(len(knownIDs))]
				}
				cnt := rng.Intn(4) - 1
				cl, nxt, del := st.AutoClaim(g, c, idleDur, start, cnt)
				args = append(args, "AC", g, c, strconv.Itoa(idleInt), strconv.FormatUint(start.Ms, 10), strconv.FormatUint(start.Seq, 10), strconv.Itoa(cnt))
				emit(fmt.Sprintf("AC:%s|%d-%d|%s", formatStreamEntries(cl), nxt.Ms, nxt.Seq, formatStreamIDs(del)))
			}
		default: // GroupDeleteConsumer + full state snapshot
			g := groups[rng.Intn(len(groups))]
			c := consumers[rng.Intn(len(consumers))]
			n := st.GroupDeleteConsumer(g, c)
			args = append(args, "DC", g, c)
			emit(fmt.Sprintf("DC:%d", n))
		}

		if step%20 == 0 || step == 259 {
			f, fok := st.FirstID()
			l := st.LastID()
			var all []stream.Entry
			for e := range st.Range(stream.MinID, stream.MaxID, 0) {
				all = append(all, e)
			}
			args = append(args, "ST")
			emit(fmt.Sprintf("ST:%d:%d-%d:%d:%d-%d:%s",
				st.Len(), f.Ms, f.Seq, boolInt(fok), l.Ms, l.Seq, formatStreamEntries(all)))
		}
	}

	compareTraces(t, "stream", strings.TrimSpace(goTrace.String()), runDriver(t, bin, prefix, args))
}
