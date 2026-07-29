// Package kvstore is the reference solution for exercise 05.
package kvstore

import (
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"sync"
)

// ErrCorrupt is returned by Open when a complete record fails its checksum.
var ErrCorrupt = errors.New("kvstore: corrupt record")

const (
	headerSize = 13 // crc(4) + flags(1) + klen(4) + vlen(4)
	flagTomb   = 1 << 0
)

// entry is the keydir value: where to find the newest value for a key.
type entry struct {
	valOff int64
	valLen uint32
}

// Store is a log-structured key/value store backed by a single append-only file.
type Store struct {
	mu     sync.RWMutex
	f      *os.File
	end    int64 // offset one past the last valid byte; where the next record lands
	keydir map[string]entry
	closed bool
}

// Open opens or creates the log at path and replays it to rebuild the index.
func Open(path string) (*Store, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, err
	}
	s := &Store{f: f, keydir: make(map[string]entry)}
	if err := s.replay(); err != nil {
		_ = f.Close()
		return nil, err
	}
	return s, nil
}

// replay scans the log from byte 0 and rebuilds the keydir.
//
// Records are applied in file order, so a later record for a key naturally
// overwrites an earlier one - the log *is* the history, and the last write
// wins by construction.
func (s *Store) replay() error {
	size, err := s.f.Seek(0, io.SeekEnd)
	if err != nil {
		return err
	}

	var (
		off    int64
		header [headerSize]byte
	)
	for off < size {
		remaining := size - off

		// Case 1: not even a full header left. Torn write.
		if remaining < headerSize {
			return s.truncateTail(off)
		}
		if _, err := s.f.ReadAt(header[:], off); err != nil {
			return err
		}
		var (
			want  = binary.LittleEndian.Uint32(header[0:4])
			flags = header[4]
			klen  = binary.LittleEndian.Uint32(header[5:9])
			vlen  = binary.LittleEndian.Uint32(header[9:13])
		)

		// Case 2: the header claims more bytes than the file holds. Torn
		// write - and critically, this check happens BEFORE we allocate,
		// so a garbage length can never make us allocate 4GB.
		total := int64(headerSize) + int64(klen) + int64(vlen)
		if total > remaining {
			return s.truncateTail(off)
		}

		payload := make([]byte, int64(klen)+int64(vlen))
		if _, err := s.f.ReadAt(payload, off+headerSize); err != nil {
			return err
		}

		// Case 3: every byte is present but the checksum disagrees. This is
		// not a torn write - it is bit rot or a bug. Refuse to open rather
		// than silently discarding a customer's data.
		if got := checksum(flags, klen, vlen, payload); got != want {
			return fmt.Errorf("%w at offset %d: crc %08x, want %08x", ErrCorrupt, off, got, want)
		}

		key := string(payload[:klen])
		if flags&flagTomb != 0 {
			delete(s.keydir, key)
		} else {
			s.keydir[key] = entry{valOff: off + headerSize + int64(klen), valLen: vlen}
		}
		off += total
	}

	s.end = off
	return nil
}

// truncateTail discards a partial record so the next append is not corrupted
// by the debris of the crash that produced it.
func (s *Store) truncateTail(off int64) error {
	if err := s.f.Truncate(off); err != nil {
		return err
	}
	s.end = off
	return nil
}

// checksum covers every byte from `flags` to the end of the record.
func checksum(flags byte, klen, vlen uint32, payload []byte) uint32 {
	h := crc32.NewIEEE()
	var meta [9]byte
	meta[0] = flags
	binary.LittleEndian.PutUint32(meta[1:5], klen)
	binary.LittleEndian.PutUint32(meta[5:9], vlen)
	_, _ = h.Write(meta[:])
	_, _ = h.Write(payload)
	return h.Sum32()
}

// Put stores value under key.
func (s *Store) Put(key, value []byte) error {
	return s.append(key, value, false)
}

// Delete appends a tombstone for key.
func (s *Store) Delete(key []byte) error {
	return s.append(key, nil, true)
}

func (s *Store) append(key, value []byte, tombstone bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return os.ErrClosed
	}

	var flags byte
	if tombstone {
		flags = flagTomb
	}
	klen, vlen := uint32(len(key)), uint32(len(value))

	payload := make([]byte, 0, len(key)+len(value))
	payload = append(payload, key...)
	payload = append(payload, value...)

	rec := make([]byte, headerSize, headerSize+len(payload))
	binary.LittleEndian.PutUint32(rec[0:4], checksum(flags, klen, vlen, payload))
	rec[4] = flags
	binary.LittleEndian.PutUint32(rec[5:9], klen)
	binary.LittleEndian.PutUint32(rec[9:13], vlen)
	rec = append(rec, payload...)

	// One WriteAt for the whole record. Splitting it into several writes
	// would widen the window in which a crash leaves a half-record, and
	// would let concurrent writers interleave.
	if _, err := s.f.WriteAt(rec, s.end); err != nil {
		return err
	}

	// The index is only updated after the write succeeds. If the write
	// fails, the keydir still points at the previous value - stale, but
	// never dangling.
	//
	// Note there is no fsync here: we have handed the bytes to the kernel,
	// not to the disk. A process crash is survivable, a machine power-loss
	// is not. A real system makes this a policy knob (fsync per write, per
	// N ms, or never) because it is the single biggest lever on write
	// throughput, and the client's "OK" means whatever you chose here.
	if tombstone {
		delete(s.keydir, string(key))
	} else {
		s.keydir[string(key)] = entry{valOff: s.end + headerSize + int64(klen), valLen: vlen}
	}
	s.end += int64(len(rec))
	return nil
}

// Get returns the current value for key.
func (s *Store) Get(key []byte) ([]byte, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed {
		return nil, false, os.ErrClosed
	}

	e, ok := s.keydir[string(key)]
	if !ok {
		return nil, false, nil
	}
	if e.valLen == 0 {
		return []byte{}, true, nil // an empty value is a value, not a deletion
	}

	// A fresh buffer per read: handing out a shared slice would let one
	// caller's mutation corrupt another's view.
	buf := make([]byte, e.valLen)
	// ReadAt on the shared *os.File is safe for concurrent use because it
	// does not touch the file's seek offset. That is the whole reason this
	// uses ReadAt/WriteAt rather than Read/Write plus Seek.
	if _, err := s.f.ReadAt(buf, e.valOff); err != nil {
		return nil, false, err
	}
	return buf, true, nil
}

// Keys returns all live keys in unspecified order.
func (s *Store) Keys() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]string, 0, len(s.keydir))
	for k := range s.keydir {
		out = append(out, k)
	}
	return out
}

// Sync flushes the log to stable storage.
func (s *Store) Sync() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return os.ErrClosed
	}
	return s.f.Sync()
}

// Close syncs and closes the log.
func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	if err := s.f.Sync(); err != nil {
		_ = s.f.Close()
		return err
	}
	return s.f.Close()
}
