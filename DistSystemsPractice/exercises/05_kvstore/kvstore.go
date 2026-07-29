// Package kvstore implements a Bitcask-style append-only key/value store with
// crash recovery.
//
// # EXERCISE
//
// This is the storage-engine half of every "design a distributed database"
// question, and it is small enough to actually build. The design:
//
//   - All writes append a record to a single log file. Never update in place.
//   - An in-memory "keydir" maps key -> (offset, length) of the newest record.
//   - Reads consult the keydir, then do exactly one seek+read.
//   - Deletes append a tombstone record.
//   - On Open, replay the whole log from byte 0 to rebuild the keydir.
//
// Record layout, all integers little-endian:
//
//	offset  size  field
//	     0     4  crc32 (IEEE) over every byte from `flags` to the end
//	     4     1  flags: bit0 set = tombstone (a delete)
//	     5     4  klen
//	     9     4  vlen
//	    13  klen  key
//	13+klen vlen  value
//
// Crash semantics you must implement:
//
//   - Truncated tail. A process killed mid-write leaves a partial record at
//     the end of the file. That is normal and recoverable: discard everything
//     from the start of the partial record onward (truncate the file) and
//     carry on. Treat "the header is short", "the payload is short", and
//     "klen+vlen claims more bytes than the file has left" all as a
//     truncated tail.
//   - Real corruption. A record whose bytes are all present but whose CRC does
//     not match is bit rot or a bug, not a torn write. Refuse to open:
//     return ErrCorrupt. Silently dropping data here is how you lose a
//     customer's telemetry forever.
//
// Implement Open, Put, Get, Delete, Keys, Sync and Close.
// Run: go test ./exercises/05_kvstore/
//
// Things the interviewer will probe once it works:
//   - The log grows without bound. Design compaction. How do you do it
//     without blocking writes? (Merge into a new file + hint files.)
//   - Every key must fit in RAM. When does that stop being acceptable, and
//     what do you switch to? (LSM tree with SSTables + bloom filters.)
//   - Where exactly is the fsync, and what does a client's "OK" promise?
//   - Now replicate this across three nodes. What's the write path?
package kvstore

import "errors"

// ErrCorrupt is returned by Open when the log contains a complete record whose
// checksum does not match its contents.
var ErrCorrupt = errors.New("kvstore: corrupt record")

// Store is a log-structured key/value store backed by a single file.
// It must be safe for concurrent use.
type Store struct {
	// TODO: add fields.
	//
	// You need: a mutex, the open *os.File, the current end-of-file offset
	// (so Put knows where its record lands), and the keydir - a
	// map[string]entry where entry holds the value's offset and length.
}

// Open opens or creates the log at path and replays it to rebuild the index.
func Open(path string) (*Store, error) {
	// TODO
	panic("not implemented")
}

// Put stores value under key, overwriting any previous value. An empty (but
// non-nil) value is a legal value and is distinct from a deleted key.
func (s *Store) Put(key, value []byte) error {
	// TODO
	panic("not implemented")
}

// Get returns the current value for key. ok is false if the key was never
// written or has been deleted. The returned slice is a private copy: the
// caller may modify it freely.
func (s *Store) Get(key []byte) (value []byte, ok bool, err error) {
	// TODO
	panic("not implemented")
}

// Delete appends a tombstone for key and drops it from the index. Deleting a
// key that is not present is not an error.
func (s *Store) Delete(key []byte) error {
	// TODO
	panic("not implemented")
}

// Keys returns all live keys in unspecified order.
func (s *Store) Keys() []string {
	// TODO
	panic("not implemented")
}

// Sync flushes the log to stable storage.
func (s *Store) Sync() error {
	// TODO
	panic("not implemented")
}

// Close syncs and closes the log. Using the Store afterwards is an error.
func (s *Store) Close() error {
	// TODO
	panic("not implemented")
}
