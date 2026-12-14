package verification

import (
	"bytes"
	"encoding/binary"
	"path/filepath"
	"testing"

	"github.com/pschlump/pluto/b_tree_disk_ts"
	"github.com/pschlump/pluto/database_disk_ts"
	"github.com/pschlump/pluto/hash_index_disk_ts"
)

func openPhase42DB(t *testing.T, dir string) *database_disk_ts.DB[uint64, [8]byte] {
	t.Helper()
	db, err := database_disk_ts.OpenDB[uint64, [8]byte](
		database_disk_ts.DBConfig{Path: filepath.Join(dir, "records.db")},
		hash_index_disk_ts.IndexConfig[uint64]{Name: "by-id", KeySize: 8,
			EncodeKey: func(k uint64, b []byte) { binary.BigEndian.PutUint64(b, k) },
			DecodeKey: func(b []byte) uint64 { return binary.BigEndian.Uint64(b) }},
		b_tree_disk_ts.TreeConfig[[8]byte]{Name: "by-name", KeySize: 8,
			EncodeKey: func(k [8]byte, b []byte) { copy(b, k[:]) },
			DecodeKey: func(b []byte) (k [8]byte) { copy(k[:], b); return },
			Compare:   func(a, b [8]byte) int { return bytes.Compare(a[:], b[:]) }})
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func TestPhase42CrossIndexPersistence(t *testing.T) {
	dir := t.TempDir()
	db := openPhase42DB(t, dir)
	name := [8]byte{'a', 'l', 'p', 'h', 'a'}
	if _, err := db.Put(7, name, []byte("record")); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db = openPhase42DB(t, dir)
	if got, found, err := db.GetByID(7); err != nil || !found || string(got) != "record" {
		t.Fatalf("GetByID = %q, %v, %v", got, found, err)
	}
	if got, found, err := db.GetByName(name); err != nil || !found || string(got) != "record" {
		t.Fatalf("GetByName = %q, %v, %v", got, found, err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
}
