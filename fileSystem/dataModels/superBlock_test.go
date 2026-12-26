package datamodels

import (
	"encoding/binary"
	"errors"
	"strings"
	"testing"
)

type superBlockMockFS struct {
	blockSize  uint32
	blockCount uint64
	data       []byte
	readErr    error
	writeErr   error
	flushErr   error
	closeErr   error
	readCalls  int
	writeCalls int
	lastBlock  uint64
	readSize   int
}

func (m *superBlockMockFS) ReadBlocks(startBlock uint64, count uint32) ([]byte, error) {
	m.readCalls++
	m.lastBlock = startBlock
	if m.readErr != nil {
		return nil, m.readErr
	}
	size := int(uint64(m.blockSize) * uint64(count))
	if m.readSize != 0 {
		size = m.readSize
	}
	if len(m.data) >= size {
		return append([]byte(nil), m.data[:size]...), nil
	}
	out := make([]byte, size)
	copy(out, m.data)
	return out, nil
}

func (m *superBlockMockFS) WriteBlocks(startBlock uint64, data []byte) error {
	m.writeCalls++
	m.lastBlock = startBlock
	if m.writeErr != nil {
		return m.writeErr
	}
	m.data = append([]byte(nil), data...)
	return nil
}
func (m *superBlockMockFS) BlockSize() uint32  { return m.blockSize }
func (m *superBlockMockFS) BlockCount() uint64 { return m.blockCount }
func (m *superBlockMockFS) Flush() error       { return m.flushErr }
func (m *superBlockMockFS) Close() error       { return m.closeErr }

func validSuperBlockForTest(total uint64) *SuperBlock {
	return &SuperBlock{
		Version:           SUPPORTED_VERSION,
		BlockSize:         4096,
		TotalBlocks:       total,
		FreeBlocks:        total - 32807,
		BlockBitmapStart:  2,
		BlockBitmapLength: 4,
		InodeBitmapStart:  6,
		InodeBitmapLength: 32,
		InodeTableStart:   38,
		InodeTableLength:  32768,
		DataRegionStart:   32806,
		DataRegionLength:  total - 32807,
		RootInodeNumber:   0,
		InodeSize:         EXPECTED_INODE_SIZE,
		TotalInodes:       uint64(MAX_INODES_SUPPORTED),
	}
}

func TestSuperBlockValidatePositive(t *testing.T) {
	fs := &superBlockMockFS{blockSize: 4096, blockCount: 100000}
	sb := validSuperBlockForTest(100000)
	if err := sb.Validate(fs); err != nil {
		t.Fatalf("valid superblock rejected: %v", err)
	}
}

func TestSuperBlockValidateNil(t *testing.T) {
	sb := validSuperBlockForTest(100000)
	if err := sb.Validate(nil); err == nil || !strings.Contains(err.Error(), "filesystem is nil") {
		t.Fatalf("expected nil filesystem error, got %v", err)
	}
	var nilSB *SuperBlock
	fs := &superBlockMockFS{blockSize: 4096, blockCount: 100000}
	if err := nilSB.Validate(fs); err == nil || !strings.Contains(err.Error(), "superblock is nil") {
		t.Fatalf("expected nil superblock error, got %v", err)
	}
}

func TestSuperBlockValidateErrors(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*SuperBlock)
		fs     *superBlockMockFS
		want   string
	}{
		{name: "unsupported version", fs: &superBlockMockFS{blockSize: 4096, blockCount: 100000}, mutate: func(sb *SuperBlock) { sb.Version = 99 }, want: "unsupported filesystem version"},
		{name: "zero block size", fs: &superBlockMockFS{blockSize: 4096, blockCount: 100000}, mutate: func(sb *SuperBlock) { sb.BlockSize = 0 }, want: "block size cannot be zero"},
		{name: "block size mismatch", fs: &superBlockMockFS{blockSize: 4096, blockCount: 100000}, mutate: func(sb *SuperBlock) { sb.BlockSize = 512 }, want: "block size mismatch"},
		{name: "zero total blocks", fs: &superBlockMockFS{blockSize: 4096, blockCount: 100000}, mutate: func(sb *SuperBlock) { sb.TotalBlocks = 0 }, want: "total blocks cannot be zero"},
		{name: "disk size mismatch", fs: &superBlockMockFS{blockSize: 4096, blockCount: 99999}, mutate: func(sb *SuperBlock) {}, want: "disk size mismatch"},
		{name: "free blocks exceed total", fs: &superBlockMockFS{blockSize: 4096, blockCount: 100000}, mutate: func(sb *SuperBlock) { sb.FreeBlocks = 100001 }, want: "free blocks cannot exceed"},
		{name: "bad inode size", fs: &superBlockMockFS{blockSize: 4096, blockCount: 100000}, mutate: func(sb *SuperBlock) { sb.InodeSize = 64 }, want: "unsupported inode size"},
		{name: "zero inodes", fs: &superBlockMockFS{blockSize: 4096, blockCount: 100000}, mutate: func(sb *SuperBlock) { sb.TotalInodes = 0 }, want: "total inodes cannot be zero"},
		{name: "root outside table", fs: &superBlockMockFS{blockSize: 4096, blockCount: 100000}, mutate: func(sb *SuperBlock) { sb.RootInodeNumber = sb.TotalInodes }, want: "root inode number"},
		{name: "zero region length", fs: &superBlockMockFS{blockSize: 4096, blockCount: 100000}, mutate: func(sb *SuperBlock) { sb.DataRegionLength = 0 }, want: "data region region cannot have zero length"},
		{name: "region exceeds disk", fs: &superBlockMockFS{blockSize: 4096, blockCount: 100000}, mutate: func(sb *SuperBlock) { sb.DataRegionStart = 100000 }, want: "data region region exceeds disk"},
		{name: "overlapping regions", fs: &superBlockMockFS{blockSize: 4096, blockCount: 100000}, mutate: func(sb *SuperBlock) { sb.DataRegionStart = 2; sb.DataRegionLength = 10 }, want: "overlaps"},
		{name: "block bitmap too small", fs: &superBlockMockFS{blockSize: 4096, blockCount: 100000}, mutate: func(sb *SuperBlock) { sb.BlockBitmapLength = 0 }, want: "region cannot have zero length"},
		{name: "inode bitmap too small", fs: &superBlockMockFS{blockSize: 4096, blockCount: 100000}, mutate: func(sb *SuperBlock) { sb.InodeBitmapLength = 1 }, want: "inode bitmap is too small"},
		{name: "inode table too small", fs: &superBlockMockFS{blockSize: 4096, blockCount: 100000}, mutate: func(sb *SuperBlock) { sb.InodeTableLength = 1 }, want: "inode table is too small"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sb := validSuperBlockForTest(100000)
			if tt.mutate != nil {
				tt.mutate(sb)
			}
			err := sb.Validate(tt.fs)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("expected error containing %q, got %v", tt.want, err)
			}
		})
	}
}

func TestSuperBlockWriteReadRoundTrip(t *testing.T) {
	fs := &superBlockMockFS{blockSize: 4096, blockCount: 100000}
	sb := validSuperBlockForTest(100000)
	sb.Magic = magic

	if err := sb.Write(fs, SUPER_BLOCK_NUMBER); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if fs.lastBlock != SUPER_BLOCK_NUMBER {
		t.Errorf("wrote block %d, want %d", fs.lastBlock, SUPER_BLOCK_NUMBER)
	}

	got := &SuperBlock{}
	if err := got.Read(fs); err != nil {
		t.Fatalf("Read: %v", err)
	}
	if got.BlockSize != sb.BlockSize || got.TotalBlocks != sb.TotalBlocks ||
		got.InodeTableStart != sb.InodeTableStart || got.DataRegionLength != sb.DataRegionLength {
		t.Errorf("round trip mismatch: got %+v, want %+v", got, sb)
	}
}

func TestSuperBlockReadErrors(t *testing.T) {
	t.Run("nil filesystem", func(t *testing.T) {
		err := (&SuperBlock{}).Read(nil)
		if err == nil {
			t.Fatal("expected nil filesystem error")
		}
	})

	t.Run("nil superblock", func(t *testing.T) {
		fs := &superBlockMockFS{blockSize: 4096, blockCount: 100}
		var sb *SuperBlock
		if err := sb.Read(fs); err == nil {
			t.Fatal("expected nil superblock error")
		}
	})

	t.Run("read failure", func(t *testing.T) {
		fs := &superBlockMockFS{blockSize: 4096, blockCount: 100, readErr: errors.New("read failed")}
		err := (&SuperBlock{}).Read(fs)
		if err == nil || !strings.Contains(err.Error(), "read failed") {
			t.Fatalf("expected read failure, got %v", err)
		}
	})

	t.Run("wrong read size", func(t *testing.T) {
		fs := &superBlockMockFS{blockSize: 4096, blockCount: 100, data: make([]byte, 100), readSize: 100}
		err := (&SuperBlock{}).Read(fs)
		if err == nil || !strings.Contains(err.Error(), "invalid superblock size") {
			t.Fatalf("expected invalid size, got %v", err)
		}
	})

	t.Run("bad magic", func(t *testing.T) {
		fs := &superBlockMockFS{blockSize: 4096, blockCount: 100000, data: make([]byte, 4096)}
		err := (&SuperBlock{}).Read(fs)
		if err == nil || !strings.Contains(err.Error(), "not a MoonLight filesystem") {
			t.Fatalf("expected bad magic, got %v", err)
		}
	})

	t.Run("unsupported version", func(t *testing.T) {
		fs := &superBlockMockFS{blockSize: 4096, blockCount: 100000}
		fs.data = make([]byte, 4096)
		copy(fs.data[:8], magic[:])
		binary.LittleEndian.PutUint32(fs.data[8:12], 99)
		binary.LittleEndian.PutUint32(fs.data[12:16], 4096)
		err := (&SuperBlock{}).Read(fs)
		if err == nil || !strings.Contains(err.Error(), "unsupported filesystem version") {
			t.Fatalf("expected unsupported version, got %v", err)
		}
	})
}

func TestSuperBlockWriteErrors(t *testing.T) {
	t.Run("nil filesystem", func(t *testing.T) {
		if err := validSuperBlockForTest(100000).Write(nil, 1); err == nil {
			t.Fatal("expected nil filesystem error")
		}
	})

	t.Run("nil superblock", func(t *testing.T) {
		fs := &superBlockMockFS{blockSize: 4096, blockCount: 100000}
		var sb *SuperBlock
		if err := sb.Write(fs, 1); err == nil {
			t.Fatal("expected nil superblock error")
		}
	})

	t.Run("block size mismatch", func(t *testing.T) {
		fs := &superBlockMockFS{blockSize: 4096, blockCount: 100000}
		sb := validSuperBlockForTest(100000)
		sb.BlockSize = 512
		if err := sb.Write(fs, 1); err == nil || !strings.Contains(err.Error(), "block size mismatch") {
			t.Fatalf("expected mismatch, got %v", err)
		}
	})

	t.Run("invalid superblock", func(t *testing.T) {
		fs := &superBlockMockFS{blockSize: 4096, blockCount: 100000}
		sb := validSuperBlockForTest(100000)
		sb.Version = 99
		if err := sb.Write(fs, 1); err == nil || !strings.Contains(err.Error(), "refusing to write invalid superblock") {
			t.Fatalf("expected invalid superblock, got %v", err)
		}
	})

	t.Run("write failure", func(t *testing.T) {
		fs := &superBlockMockFS{blockSize: 4096, blockCount: 100000, writeErr: errors.New("write failed")}
		sb := validSuperBlockForTest(100000)
		if err := sb.Write(fs, 1); err == nil || !strings.Contains(err.Error(), "write failed") {
			t.Fatalf("expected write failure, got %v", err)
		}
	})
}

func TestWriteBackup(t *testing.T) {
	fs := &superBlockMockFS{blockSize: 4096, blockCount: 100000}
	sb := validSuperBlockForTest(100000)
	if err := sb.WriteBackup(fs); err != nil {
		t.Fatalf("WriteBackup: %v", err)
	}
	if fs.lastBlock != 99998 {
		t.Errorf("backup block: got %d, want 99998", fs.lastBlock)
	}
}
