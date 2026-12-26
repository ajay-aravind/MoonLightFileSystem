package datamodels

import (
	"encoding/binary"
	"errors"
	"strings"
	"testing"
)

type inodeMockFS struct {
	blockSize  uint32
	blockCount uint64
	blocks     map[uint64][]byte
	readErr    error
	writeErr   error
	readCalls  int
	writeCalls int
	lastBlock  uint64
}

func newInodeMockFS() *inodeMockFS {
	return &inodeMockFS{
		blockSize:  4096,
		blockCount: 100,
		blocks:     make(map[uint64][]byte),
	}
}
func (m *inodeMockFS) ReadBlocks(start uint64, count uint32) ([]byte, error) {
	m.readCalls++
	m.lastBlock = start
	if m.readErr != nil {
		return nil, m.readErr
	}
	size := int(uint64(m.blockSize) * uint64(count))
	if data, ok := m.blocks[start]; ok {
		out := make([]byte, size)
		copy(out, data)
		return out, nil
	}
	return make([]byte, size), nil
}
func (m *inodeMockFS) WriteBlocks(start uint64, data []byte) error {
	m.writeCalls++
	m.lastBlock = start
	if m.writeErr != nil {
		return m.writeErr
	}
	m.blocks[start] = append([]byte(nil), data...)
	return nil
}
func (m *inodeMockFS) BlockSize() uint32  { return m.blockSize }
func (m *inodeMockFS) BlockCount() uint64 { return m.blockCount }
func (m *inodeMockFS) Flush() error       { return nil }
func (m *inodeMockFS) Close() error       { return nil }

func inodeTestSuperBlock() *SuperBlock {
	return &SuperBlock{
		BlockSize:        4096,
		InodeSize:        128,
		InodeTableStart:  10,
		InodeTableLength: 2,
		TotalInodes:      64,
	}
}

func TestInodeWritePositive(t *testing.T) {
	fs := newInodeMockFS()
	sb := inodeTestSuperBlock()
	in := &Inode{
		Type:           INODE_TYPE_FILE,
		Flags:          3,
		Mode:           0x1A4,
		UID:            100,
		GID:            200,
		LinkCount:      2,
		Size:           123456,
		ATime:          -10,
		MTime:          20,
		CTime:          30,
		Generation:     99,
		DirectBlocks:   [6]uint64{1, 2, 3, 4, 5, 6},
		SingleIndirect: 7,
		DoubleIndirect: 8,
		TripleIndirect: 9,
	}

	if err := in.Write(fs, sb, 0); err != nil {
		t.Fatalf("write inode 0: %v", err)
	}
	if err := in.Write(fs, sb, 31); err != nil {
		t.Fatalf("write inode 31: %v", err)
	}

	data0 := fs.blocks[10]
	if data0 == nil {
		t.Fatal("inode 0 block was not written")
	}
	if data0[0] != INODE_TYPE_FILE || binary.LittleEndian.Uint32(data0[12:16]) != 2 {
		t.Errorf("unexpected inode fields: first=%d linkcount=%d", data0[0], binary.LittleEndian.Uint32(data0[12:16]))
	}
	if got := binary.LittleEndian.Uint64(data0[16:24]); got != 123456 {
		t.Errorf("size: got %d, want 123456", got)
	}
	if got := binary.LittleEndian.Uint64(data0[104:112]); got != 7 {
		t.Errorf("single indirect: got %d, want 7", got)
	}

	data31 := fs.blocks[10]
	offset := uint64(31) * 128 % uint64(fs.blockSize)
	if got := binary.LittleEndian.Uint64(data31[offset+48 : offset+56]); got != 99 {
		t.Errorf("inode 31 generation: got %d, want 99", got)
	}
}

func TestInodeWriteErrors(t *testing.T) {
	tests := []struct {
		name   string
		setup  func(*inodeMockFS, *SuperBlock)
		number uint32
		want   string
	}{
		{name: "nil filesystem", setup: func(_ *inodeMockFS, _ *SuperBlock) {}, number: 0, want: "filesystem is nil"},
		{name: "nil superblock", setup: func(_ *inodeMockFS, _ *SuperBlock) {}, number: 0, want: "superblock is nil"},
		{name: "zero inode size", setup: func(_ *inodeMockFS, sb *SuperBlock) { sb.InodeSize = 0 }, number: 0, want: "inode size cannot be zero"},
		{name: "small inode size", setup: func(_ *inodeMockFS, sb *SuperBlock) { sb.InodeSize = 64 }, number: 0, want: "inode size is too small"},
		{name: "inode outside table", setup: func(_ *inodeMockFS, sb *SuperBlock) {}, number: 64, want: "outside inode table"},
		{name: "inode exceeds table capacity", setup: func(_ *inodeMockFS, sb *SuperBlock) { sb.InodeTableLength = 1 }, number: 32, want: "exceeds inode table capacity"},
		{name: "read failure", setup: func(fs *inodeMockFS, _ *SuperBlock) { fs.readErr = errors.New("inode read failed") }, number: 1, want: "inode read failed"},
		{name: "invalid read size", setup: func(fs *inodeMockFS, _ *SuperBlock) { fs.blockSize = 64 }, number: 0, want: "invalid inode block size"},
		{name: "write failure", setup: func(fs *inodeMockFS, _ *SuperBlock) { fs.writeErr = errors.New("inode write failed") }, number: 1, want: "inode write failed"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fs := newInodeMockFS()
			sb := inodeTestSuperBlock()
			tt.setup(fs, sb)
			var got error
			if tt.name == "nil filesystem" {
				got = (&Inode{}).Write(nil, sb, tt.number)
			} else if tt.name == "nil superblock" {
				got = (&Inode{}).Write(fs, nil, tt.number)
			} else {
				got = (&Inode{}).Write(fs, sb, tt.number)
			}
			if got == nil || !strings.Contains(got.Error(), tt.want) {
				t.Fatalf("expected error containing %q, got %v", tt.want, got)
			}
		})
	}
}

func TestInodeCrossBlockOffsets(t *testing.T) {
	fs := newInodeMockFS()
	sb := inodeTestSuperBlock()
	in := &Inode{Type: INODE_TYPE_DIRECTORY, Generation: 77}

	if err := in.Write(fs, sb, 32); err != nil {
		t.Fatalf("write inode 32: %v", err)
	}
	if fs.lastBlock != 11 {
		t.Errorf("inode 32 block: got %d, want 11", fs.lastBlock)
	}
	data := fs.blocks[11]
	if got := binary.LittleEndian.Uint64(data[48:56]); got != 77 {
		t.Errorf("generation: got %d, want 77", got)
	}
}
