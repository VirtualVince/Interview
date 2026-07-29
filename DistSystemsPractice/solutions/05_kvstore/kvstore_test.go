package kvstore

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func tempLog(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "data.log")
}

func mustOpen(t *testing.T, path string) *Store {
	t.Helper()
	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open(%s): %v", path, err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func mustGet(t *testing.T, s *Store, key string) string {
	t.Helper()
	v, ok, err := s.Get([]byte(key))
	if err != nil {
		t.Fatalf("Get(%q): %v", key, err)
	}
	if !ok {
		t.Fatalf("Get(%q): key not found", key)
	}
	return string(v)
}

func TestPutGet(t *testing.T) {
	s := mustOpen(t, tempLog(t))

	if err := s.Put([]byte("battery/soc"), []byte("87")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if got := mustGet(t, s, "battery/soc"); got != "87" {
		t.Fatalf("Get = %q, want %q", got, "87")
	}

	if _, ok, err := s.Get([]byte("nope")); err != nil || ok {
		t.Fatalf("Get(missing) = (_, %v, %v), want (_, false, nil)", ok, err)
	}
}

func TestOverwrite(t *testing.T) {
	s := mustOpen(t, tempLog(t))
	for _, v := range []string{"1", "22", "333", "4"} {
		if err := s.Put([]byte("k"), []byte(v)); err != nil {
			t.Fatalf("Put(%q): %v", v, err)
		}
		if got := mustGet(t, s, "k"); got != v {
			t.Fatalf("after Put(%q), Get = %q", v, got)
		}
	}
}

func TestEmptyValueIsNotDeletion(t *testing.T) {
	s := mustOpen(t, tempLog(t))
	if err := s.Put([]byte("k"), []byte{}); err != nil {
		t.Fatalf("Put: %v", err)
	}
	v, ok, err := s.Get([]byte("k"))
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if !ok {
		t.Fatal("key with an empty value reads as missing; empty != deleted")
	}
	if len(v) != 0 {
		t.Fatalf("Get = %q, want empty", v)
	}
}

func TestDelete(t *testing.T) {
	s := mustOpen(t, tempLog(t))
	if err := s.Put([]byte("k"), []byte("v")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if err := s.Delete([]byte("k")); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, ok, _ := s.Get([]byte("k")); ok {
		t.Fatal("Get after Delete found the key")
	}
	if err := s.Delete([]byte("never-existed")); err != nil {
		t.Fatalf("Delete of an absent key returned %v, want nil", err)
	}
	// A key can come back after deletion.
	if err := s.Put([]byte("k"), []byte("v2")); err != nil {
		t.Fatalf("Put after Delete: %v", err)
	}
	if got := mustGet(t, s, "k"); got != "v2" {
		t.Fatalf("Get after resurrect = %q, want v2", got)
	}
}

func TestGetReturnsACopy(t *testing.T) {
	s := mustOpen(t, tempLog(t))
	_ = s.Put([]byte("k"), []byte("original"))

	v, _, _ := s.Get([]byte("k"))
	copy(v, "MANGLED!")

	if got := mustGet(t, s, "k"); got != "original" {
		t.Fatalf("mutating a returned value corrupted the store: Get = %q", got)
	}
}

func TestKeys(t *testing.T) {
	s := mustOpen(t, tempLog(t))
	_ = s.Put([]byte("a"), []byte("1"))
	_ = s.Put([]byte("b"), []byte("2"))
	_ = s.Put([]byte("c"), []byte("3"))
	_ = s.Delete([]byte("b"))

	got := map[string]bool{}
	for _, k := range s.Keys() {
		got[k] = true
	}
	if len(got) != 2 || !got["a"] || !got["c"] {
		t.Fatalf("Keys = %v, want [a c]", s.Keys())
	}
}

func TestRecoveryAfterReopen(t *testing.T) {
	path := tempLog(t)

	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	for i := 0; i < 200; i++ {
		if err := s.Put([]byte(fmt.Sprintf("key-%d", i)), []byte(fmt.Sprintf("val-%d", i))); err != nil {
			t.Fatalf("Put %d: %v", i, err)
		}
	}
	_ = s.Put([]byte("key-7"), []byte("overwritten"))
	_ = s.Delete([]byte("key-11"))
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	s2 := mustOpen(t, path)
	if got := mustGet(t, s2, "key-0"); got != "val-0" {
		t.Fatalf("after reopen key-0 = %q, want val-0", got)
	}
	if got := mustGet(t, s2, "key-199"); got != "val-199" {
		t.Fatalf("after reopen key-199 = %q, want val-199", got)
	}
	if got := mustGet(t, s2, "key-7"); got != "overwritten" {
		t.Fatalf("after reopen key-7 = %q, want the newest value", got)
	}
	if _, ok, _ := s2.Get([]byte("key-11")); ok {
		t.Fatal("after reopen, a deleted key came back: tombstone not replayed")
	}
	if n := len(s2.Keys()); n != 199 {
		t.Fatalf("after reopen len(Keys) = %d, want 199", n)
	}

	// And writes continue to work on the reopened store.
	if err := s2.Put([]byte("post-recovery"), []byte("ok")); err != nil {
		t.Fatalf("Put after recovery: %v", err)
	}
	if got := mustGet(t, s2, "post-recovery"); got != "ok" {
		t.Fatalf("post-recovery write = %q, want ok", got)
	}
}

func TestTornWriteAtTailIsRecovered(t *testing.T) {
	path := tempLog(t)

	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	_ = s.Put([]byte("a"), []byte("1"))
	_ = s.Put([]byte("b"), []byte("2"))
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	// Simulate a crash partway through appending the next record: a few
	// stray bytes, too short even for a header.
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		t.Fatalf("reopen for append: %v", err)
	}
	if _, err := f.Write([]byte{0xDE, 0xAD, 0xBE, 0xEF, 0x01}); err != nil {
		t.Fatalf("write partial record: %v", err)
	}
	_ = f.Close()

	s2, err := Open(path)
	if err != nil {
		t.Fatalf("Open after a torn write returned %v, want success", err)
	}
	t.Cleanup(func() { _ = s2.Close() })

	if got := mustGet(t, s2, "a"); got != "1" {
		t.Fatalf("a = %q after torn-write recovery, want 1", got)
	}
	if got := mustGet(t, s2, "b"); got != "2" {
		t.Fatalf("b = %q after torn-write recovery, want 2", got)
	}

	// The partial bytes must be gone, so the next append is not corrupted.
	if err := s2.Put([]byte("c"), []byte("3")); err != nil {
		t.Fatalf("Put after recovery: %v", err)
	}
	if err := s2.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	s3 := mustOpen(t, path)
	for k, want := range map[string]string{"a": "1", "b": "2", "c": "3"} {
		if got := mustGet(t, s3, k); got != want {
			t.Fatalf("%s = %q, want %q - the torn tail was not truncated", k, got, want)
		}
	}
}

func TestTruncatedPayloadIsRecovered(t *testing.T) {
	path := tempLog(t)

	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	_ = s.Put([]byte("a"), []byte("1"))
	_ = s.Put([]byte("bbbb"), []byte("2222"))
	_ = s.Close()

	// Chop the last 3 bytes: a complete header whose payload is short.
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if err := os.WriteFile(path, data[:len(data)-3], 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	s2, err := Open(path)
	if err != nil {
		t.Fatalf("Open with a truncated payload returned %v, want success", err)
	}
	t.Cleanup(func() { _ = s2.Close() })

	if got := mustGet(t, s2, "a"); got != "1" {
		t.Fatalf("a = %q, want 1", got)
	}
	if _, ok, _ := s2.Get([]byte("bbbb")); ok {
		t.Fatal("a record with a truncated payload was accepted")
	}
}

func TestCorruptRecordIsRejected(t *testing.T) {
	path := tempLog(t)

	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	_ = s.Put([]byte("a"), []byte("1"))
	_ = s.Put([]byte("b"), []byte("2"))
	_ = s.Close()

	// Bit rot: flip a bit inside a complete record. Lengths stay valid, so
	// this is not a torn write - the CRC must catch it.
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	data[len(data)-1] ^= 0xFF
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	if _, err := Open(path); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("Open on a corrupt log = %v, want ErrCorrupt", err)
	}
}

func TestLargeValues(t *testing.T) {
	s := mustOpen(t, tempLog(t))

	big := bytes.Repeat([]byte("x"), 1<<20) // 1 MiB
	if err := s.Put([]byte("big"), big); err != nil {
		t.Fatalf("Put: %v", err)
	}
	v, ok, err := s.Get([]byte("big"))
	if err != nil || !ok {
		t.Fatalf("Get(big) = (_, %v, %v)", ok, err)
	}
	if !bytes.Equal(v, big) {
		t.Fatalf("large value round-trip failed: got %d bytes, want %d", len(v), len(big))
	}
}

// Run with -race.
func TestConcurrentAccess(t *testing.T) {
	s := mustOpen(t, tempLog(t))

	var wg sync.WaitGroup
	for w := 0; w < 8; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				k := []byte(fmt.Sprintf("w%d-k%d", w, i))
				if err := s.Put(k, []byte(fmt.Sprintf("v%d", i))); err != nil {
					t.Errorf("Put: %v", err)
					return
				}
				if _, _, err := s.Get(k); err != nil {
					t.Errorf("Get: %v", err)
					return
				}
				s.Keys()
			}
		}(w)
	}
	wg.Wait()

	if n := len(s.Keys()); n != 800 {
		t.Fatalf("len(Keys) = %d, want 800", n)
	}
}
