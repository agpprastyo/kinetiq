package memstore

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

const (
	walLogName    = "wal.log"
	walOffsetName = "wal.offset"
)

// DiskWAL is a durable, append-only write-ahead log for ingestion events when
// Redis is disabled. Records are length-prefixed (uint32 big-endian) and synced
// to disk on Append; committed offsets are checkpointed to wal.offset and the
// log is truncated once all appended records have been committed.
type DiskWAL struct {
	mu      sync.Mutex
	dir     string
	logFile *os.File
	offset  int64
	notify  chan struct{}
}

// OpenDiskWAL opens or creates a DiskWAL in dir and loads the last committed offset.
func OpenDiskWAL(dir string) (*DiskWAL, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, errors.New("wal directory cannot be empty")
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("create wal dir: %w", err)
	}

	logPath := filepath.Join(dir, walLogName)
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o600) //nolint:gosec // controlled internal WAL path
	if err != nil {
		return nil, fmt.Errorf("open wal log: %w", err)
	}

	offset, err := loadOffset(filepath.Join(dir, walOffsetName))
	if err != nil {
		_ = f.Close()
		return nil, err
	}

	if st, serr := f.Stat(); serr == nil && offset > st.Size() {
		offset = 0
	}

	return &DiskWAL{
		dir:     dir,
		logFile: f,
		offset:  offset,
		notify:  make(chan struct{}, 1),
	}, nil
}

func loadOffset(path string) (int64, error) {
	data, err := os.ReadFile(path) //nolint:gosec // controlled internal WAL path
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return 0, nil
		}
		return 0, fmt.Errorf("read wal offset: %w", err)
	}
	s := strings.TrimSpace(string(data))
	if s == "" {
		return 0, nil
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil || v < 0 {
		return 0, nil
	}
	return v, nil
}

// Append writes a batch of records to disk, fsyncs, and notifies waiting readers.
func (w *DiskWAL) Append(records [][]byte) error {
	if len(records) == 0 {
		return nil
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	if w.logFile == nil {
		return errors.New("wal is closed")
	}

	var hdr [4]byte
	for _, rec := range records {
		binary.BigEndian.PutUint32(hdr[:], uint32(len(rec))) //nolint:gosec // bounded by IngestionMaxBodyBytes
		if _, err := w.logFile.Write(hdr[:]); err != nil {
			return fmt.Errorf("write wal header: %w", err)
		}
		if _, err := w.logFile.Write(rec); err != nil {
			return fmt.Errorf("write wal record: %w", err)
		}
	}
	if err := w.logFile.Sync(); err != nil {
		return fmt.Errorf("sync wal: %w", err)
	}

	select {
	case w.notify <- struct{}{}:
	default:
	}
	return nil
}

// ReadBatch reads up to max uncommitted records starting at the committed offset.
func (w *DiskWAL) ReadBatch(max int) ([][]byte, int64, error) {
	if max <= 0 {
		max = 50
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	if w.logFile == nil {
		return nil, w.offset, errors.New("wal is closed")
	}

	rf, err := os.Open(filepath.Join(w.dir, walLogName)) //nolint:gosec // controlled internal WAL path
	if err != nil {
		return nil, w.offset, fmt.Errorf("open wal for read: %w", err)
	}
	defer func() { _ = rf.Close() }()

	if _, err := rf.Seek(w.offset, io.SeekStart); err != nil {
		return nil, w.offset, fmt.Errorf("seek wal: %w", err)
	}

	cur := w.offset
	var out [][]byte
	var hdr [4]byte
	for len(out) < max {
		if _, err := io.ReadFull(rf, hdr[:]); err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
				break
			}
			return out, cur, err
		}
		n := binary.BigEndian.Uint32(hdr[:])
		buf := make([]byte, n)
		if _, err := io.ReadFull(rf, buf); err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
				break
			}
			return out, cur, err
		}
		cur += 4 + int64(n)
		out = append(out, buf)
	}
	return out, cur, nil
}

// Commit advances the committed offset and compacts the log file when caught up.
func (w *DiskWAL) Commit(nextOffset int64) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if nextOffset <= w.offset {
		return nil
	}
	w.offset = nextOffset

	if w.logFile != nil {
		if st, err := w.logFile.Stat(); err == nil && w.offset >= st.Size() {
			_ = w.logFile.Close()
			logPath := filepath.Join(w.dir, walLogName)
			if err := os.Truncate(logPath, 0); err == nil {
				w.offset = 0
			}
			f, oerr := os.OpenFile(logPath, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o600) //nolint:gosec // controlled internal WAL path
			if oerr != nil {
				return oerr
			}
			w.logFile = f
		}
	}

	offPath := filepath.Join(w.dir, walOffsetName)
	return os.WriteFile(offPath, []byte(strconv.FormatInt(w.offset, 10)), 0o600)
}

// Notify returns a channel signaled whenever new records are appended.
func (w *DiskWAL) Notify() <-chan struct{} {
	return w.notify
}

// Close closes the underlying WAL file.
func (w *DiskWAL) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.logFile == nil {
		return nil
	}
	err := w.logFile.Close()
	w.logFile = nil
	return err
}
