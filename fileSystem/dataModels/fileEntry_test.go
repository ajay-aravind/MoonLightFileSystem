package datamodels

import (
	"encoding/binary"
	"errors"
	"strings"
	"testing"
)

type fileEntryMockFS struct {
	blockSize  uint32
	blockCount uint64
	data       []byte
	readErr    error
	writeErr   error
	readCalls  int
	writeCalls int
	readSize   int
}

func (m *fileEntryMockFS) ReadBlocks(start uint64, count uint32) ([]byte, error) {
	m.readCalls++
	if m.readErr != nil {
		return nil, m.readErr
	}
	size := int(m.blockSize)
	if m.readSize != 0 {
		size = m.readSize
	}
	if len(m.data) != size {
		m.data = make([]byte, size)
	}
	return append([]byte(nil), m.data...), nil
}
func (m *fileEntryMockFS) WriteBlocks(start uint64, data []byte) error {
	m.writeCalls++
	if m.writeErr != nil {
		return m.writeErr
	}
	m.data = append([]byte(nil), data...)
	return nil
}
func (m *fileEntryMockFS) BlockSize() uint32  { return m.blockSize }
func (m *fileEntryMockFS) BlockCount() uint64 { return m.blockCount }
func (m *fileEntryMockFS) Flush() error       { return nil }
func (m *fileEntryMockFS) Close() error       { return nil }

func TestFileEntryWritePositive(t *testing.T) {
	fs := &fileEntryMockFS{blockSize: 4096, blockCount: 100}
	sb := &SuperBlock{BlockSize: 4096}

	first := &FileEntry{InodeNumber: 7, FilenameSize: 1, Filename: []byte(".")}
	if err := first.Write(fs, sb, 20, 0); err != nil {
		t.Fatalf("write first entry: %v", err)
	}
	if got := binary.LittleEndian.Uint64(fs.data[0:8]); got != 7 {
		t.Errorf("inode number: got %d, want 7", got)
	}
	if got := binary.LittleEndian.Uint16(fs.data[8:10]); got != 1 {
		t.Errorf("filename size: got %d, want 1", got)
	}
	if got := string(fs.data[10:11]); got != "." {
		t.Errorf("filename: got %q, want %q", got, ".")
	}

	second := &FileEntry{InodeNumber: 8, FilenameSize: 2, Filename: []byte("..")}
	if err := second.Write(fs, sb, 20, 1); err != nil {
		t.Fatalf("write second entry: %v", err)
	}
	if got := binary.LittleEndian.Uint64(fs.data[11:19]); got != 8 {
		t.Errorf("second inode number: got %d, want 8", got)
	}
	if got := binary.LittleEndian.Uint16(fs.data[19:21]); got != 2 {
		t.Errorf("second filename size: got %d, want 2", got)
	}
	if got := string(fs.data[21:23]); got != ".." {
		t.Errorf("second filename: got %q, want %q", got, "..")
	}
}

func TestFileEntryDeletedEntry(t *testing.T) {
	fs := &fileEntryMockFS{blockSize: 32, blockCount: 100}
	sb := &SuperBlock{BlockSize: 32}
	entry := &FileEntry{
		InodeNumber:  9,
		FilenameSize: 23,
		Filename:     make([]byte, 23),
	}

	err := entry.Write(fs, sb, 5, 0)
	if err == nil || !strings.Contains(err.Error(), "Not enough space") {
		t.Fatalf("expected deleted-entry not-enough-space error, got %v", err)
	}
	if got := binary.LittleEndian.Uint64(fs.data[0:8]); got != DELETED_INODE_NUMBER {
		t.Errorf("deleted inode number: got %#x, want %#x", got, DELETED_INODE_NUMBER)
	}
	if got := binary.LittleEndian.Uint16(fs.data[8:10]); got != 22 {
		t.Errorf("deleted filename size: got %d, want 22", got)
	}
}

func TestFileEntryExactBlockSpace(t *testing.T) {
	fs := &fileEntryMockFS{blockSize: 11, blockCount: 100}
	sb := &SuperBlock{BlockSize: 11}
	entry := &FileEntry{InodeNumber: 1, FilenameSize: 1, Filename: []byte("a")}
	if err := entry.Write(fs, sb, 0, 0); err != nil {
		t.Fatalf("exact fit should succeed: %v", err)
	}
}

func TestFileEntryWriteErrors(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*fileEntryMockFS, *SuperBlock, *FileEntry)
		entry *FileEntry
		want  string
	}{
		{name: "nil filesystem", entry: &FileEntry{}, want: "filesystem is nil"},
		{name: "nil superblock", entry: &FileEntry{}, want: "superblock is nil"},
		{name: "zero block size", setup: func(fs *fileEntryMockFS, sb *SuperBlock, _ *FileEntry) { sb.BlockSize = 0 }, entry: &FileEntry{}, want: "block size cannot be zero"},
		{name: "block size mismatch", setup: func(fs *fileEntryMockFS, sb *SuperBlock, _ *FileEntry) { sb.BlockSize = 128 }, entry: &FileEntry{}, want: "block size mismatch"},
		{name: "filename size mismatch", entry: &FileEntry{FilenameSize: 3, Filename: []byte("ab")}, want: "filename size mismatch"},
		{name: "read failure", setup: func(fs *fileEntryMockFS, _ *SuperBlock, _ *FileEntry) { fs.readErr = errors.New("entry read failed") }, entry: &FileEntry{}, want: "entry read failed"},
		{name: "invalid block size", setup: func(fs *fileEntryMockFS, sb *SuperBlock, _ *FileEntry) {
			fs.blockSize = 10
			fs.readSize = 9
			sb.BlockSize = 10
		}, entry: &FileEntry{}, want: "invalid data block size"},
		{name: "write failure", setup: func(fs *fileEntryMockFS, _ *SuperBlock, _ *FileEntry) { fs.writeErr = errors.New("entry write failed") }, entry: &FileEntry{FilenameSize: 1, Filename: []byte("a")}, want: "entry write failed"},
		{name: "no block header space", setup: func(fs *fileEntryMockFS, sb *SuperBlock, _ *FileEntry) {
			fs.blockSize = 9
			fs.data = make([]byte, 9)
			sb.BlockSize = 9
		}, entry: &FileEntry{}, want: "Not enough space"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fs := &fileEntryMockFS{blockSize: 4096, blockCount: 100}
			sb := &SuperBlock{BlockSize: 4096}
			if tt.setup != nil {
				tt.setup(fs, sb, tt.entry)
			}

			var err error
			if tt.name == "nil filesystem" {
				err = tt.entry.Write(nil, sb, 0, 0)
			} else if tt.name == "nil superblock" {
				err = tt.entry.Write(fs, nil, 0, 0)
			} else {
				err = tt.entry.Write(fs, sb, 0, 0)
			}
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("expected error containing %q, got %v", tt.want, err)
			}
		})
	}
}

func TestFileEntryExistingCountValidation(t *testing.T) {
	t.Run("filename exceeds block", func(t *testing.T) {
		fs := &fileEntryMockFS{blockSize: 4096, blockCount: 100, data: make([]byte, 4096)}
		binary.LittleEndian.PutUint64(fs.data[0:8], 1)
		binary.LittleEndian.PutUint16(fs.data[8:10], 5000)
		sb := &SuperBlock{BlockSize: 4096}
		err := (&FileEntry{FilenameSize: 1, Filename: []byte("a")}).Write(fs, sb, 0, 1)
		if err == nil || !strings.Contains(err.Error(), "filename exceeds data block") {
			t.Fatalf("expected filename bounds error, got %v", err)
		}
	})
}
