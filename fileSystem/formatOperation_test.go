package fileSystem

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	datamodels "github.com/ajay-aravind/MoonLightFileSystem/fileSystem/dataModels"
)

func formatTestFS(fsBlockCount uint64) (*FileSystem, *MockDevice) {
	device := NewMockDevice(512, fsBlockCount*8)
	device.readResult = make([]byte, BLOCK_SIZE)
	fs := &FileSystem{
		device:     device,
		blockSize:  BLOCK_SIZE,
		blockCount: fsBlockCount,
	}
	return fs, device
}

func validFormatSuperBlock(totalBlocks uint64) *datamodels.SuperBlock {
	return &datamodels.SuperBlock{
		Version:           1,
		BlockSize:         BLOCK_SIZE,
		TotalBlocks:       totalBlocks,
		FreeBlocks:        totalBlocks - 32835,
		BlockBitmapStart:  2,
		BlockBitmapLength: 4,
		InodeBitmapStart:  3,
		InodeBitmapLength: 32,
		InodeTableStart:   35,
		InodeTableLength:  32768,
		DataRegionStart:   32803,
		DataRegionLength:  totalBlocks - 32804,
		RootInodeNumber:   0,
		InodeSize:         datamodels.EXPECTED_INODE_SIZE,
		TotalInodes:       uint64(datamodels.MAX_INODES_SUPPORTED),
	}
}

func TestValidateDevice(t *testing.T) {
	tests := []struct {
		name      string
		fs        *FileSystem
		wantError string
	}{
		{name: "nil filesystem", fs: nil, wantError: "filesystem is nil"},
		{name: "nil device", fs: &FileSystem{blockSize: BLOCK_SIZE}, wantError: "device is nil"},
		{name: "zero device block size", fs: &FileSystem{device: NewMockDevice(0, 100), blockSize: BLOCK_SIZE}, wantError: "device block size cannot be zero"},
		{name: "zero device block count", fs: &FileSystem{device: NewMockDevice(512, 0), blockSize: BLOCK_SIZE}, wantError: "device block count cannot be zero"},
		{name: "zero filesystem block size", fs: &FileSystem{device: NewMockDevice(512, 800), blockSize: 0}, wantError: "filesystem block size cannot be zero"},
		{name: "non divisible block size", fs: &FileSystem{device: NewMockDevice(512, 800), blockSize: 6000}, wantError: "must be divisible"},
		{name: "unaligned capacity", fs: &FileSystem{device: NewMockDevice(512, 1), blockSize: 4096}, wantError: "not aligned"},
		{name: "too small", fs: &FileSystem{device: NewMockDevice(4096, 1), blockSize: 4096}, wantError: "enough space"},
		{name: "valid", fs: &FileSystem{device: NewMockDevice(512, 64), blockSize: BLOCK_SIZE}, wantError: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateDevice(tt.fs)
			if tt.wantError == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantError) {
				t.Fatalf("expected error containing %q, got %v", tt.wantError, err)
			}
		})
	}
}

func TestCalculateSuperBlock(t *testing.T) {
	fs, _ := formatTestFS(100000)
	sb, err := calculateSuperBlock(fs)
	if err != nil {
		t.Fatalf("calculateSuperBlock returned error: %v", err)
	}

	if sb.BlockSize != BLOCK_SIZE || sb.TotalBlocks != fs.BlockCount() {
		t.Fatalf("unexpected basic superblock fields: %+v", sb)
	}
	if sb.BlockBitmapStart != 2 {
		t.Errorf("block bitmap start: got %d, want 2", sb.BlockBitmapStart)
	}
	if sb.InodeTableLength != 32768 {
		t.Errorf("inode table length: got %d, want 32768", sb.InodeTableLength)
	}
	if sb.DataRegionLength == 0 {
		t.Error("expected a nonzero data region")
	}

	small, _ := formatTestFS(100)
	if _, err := calculateSuperBlock(small); err == nil {
		t.Error("expected too-small device layout to fail")
	}
}

func TestFormatPositiveAndInitialization(t *testing.T) {
	fs, device := formatTestFS(100000)
	err := Format(fs)
	if err != nil {
		t.Fatalf("Format returned error: %v", err)
	}
	if device.writeCalls == 0 {
		t.Error("expected writes during formatting")
	}
	if device.flushErr != nil {
		t.Fatal("unexpected flush error")
	}
}

func TestFormatStopsAtEachError(t *testing.T) {
	t.Run("device validation error", func(t *testing.T) {
		fs, _ := formatTestFS(100)
		err := Format(fs)
		if err == nil {
			t.Fatal("expected validation error")
		}
	})

	t.Run("device read error", func(t *testing.T) {
		fs, device := formatTestFS(100000)
		device.readErr = errors.New("read failed")
		err := Format(fs)
		if err == nil || !strings.Contains(err.Error(), "read failed") {
			t.Fatalf("expected read error, got %v", err)
		}
	})

	t.Run("device write error", func(t *testing.T) {
		fs, device := formatTestFS(100000)
		device.writeErr = errors.New("write failed")
		err := Format(fs)
		if err == nil || !strings.Contains(err.Error(), "write failed") {
			t.Fatalf("expected write error, got %v", err)
		}
	})

	t.Run("flush error", func(t *testing.T) {
		fs, device := formatTestFS(100000)
		device.flushErr = errors.New("flush failed")
		err := Format(fs)
		if err == nil || !strings.Contains(err.Error(), "flush failed") {
			t.Fatalf("expected flush error, got %v", err)
		}
	})
}

func TestInitializeInodeAndBlockBitmaps(t *testing.T) {
	fs, device := formatTestFS(100000)
	sb, err := calculateSuperBlock(fs)
	if err != nil {
		t.Fatal(err)
	}

	if err := initializeBlockBitmap(sb, fs); err != nil {
		t.Fatalf("initializeBlockBitmap: %v", err)
	}
	if err := initializeInodeBitmap(sb, fs); err != nil {
		t.Fatalf("initializeInodeBitmap: %v", err)
	}
	if err := initializeInodeTable(sb, fs); err != nil {
		t.Fatalf("initializeInodeTable: %v", err)
	}
	if device.writeCalls < 3 {
		t.Errorf("expected bitmap and table writes, got %d", device.writeCalls)
	}

	device.writeErr = errors.New("bitmap write failed")
	if err := initializeInodeBitmap(sb, fs); err == nil || !strings.Contains(err.Error(), "bitmap write failed") {
		t.Fatalf("expected inode bitmap write error, got %v", err)
	}
}

type allocationTestDevice struct {
	blockSize  uint32
	blockCount uint64
	blocks     map[uint64][]byte
	readErr    error
	writeErr   error
}

func newAllocationTestFS(fsBlockCount uint64) (*FileSystem, *allocationTestDevice) {
	device := &allocationTestDevice{
		blockSize:  512,
		blockCount: fsBlockCount * uint64(BLOCK_SIZE/512),
		blocks:     make(map[uint64][]byte),
	}
	return &FileSystem{
		device:     device,
		blockSize:  BLOCK_SIZE,
		blockCount: fsBlockCount,
	}, device
}

func (d *allocationTestDevice) BlockSize() uint32  { return d.blockSize }
func (d *allocationTestDevice) BlockCount() uint64 { return d.blockCount }
func (d *allocationTestDevice) Flush() error       { return nil }
func (d *allocationTestDevice) Close() error       { return nil }

func (d *allocationTestDevice) ReadBlocks(startBlock uint64, count uint32) ([]byte, error) {
	if d.readErr != nil {
		return nil, d.readErr
	}
	if startBlock+uint64(count) > d.blockCount {
		return nil, errors.New("read outside mock device")
	}
	data := make([]byte, int(count)*int(d.blockSize))
	for i := uint32(0); i < count; i++ {
		copy(data[int(i)*int(d.blockSize):], d.blocks[startBlock+uint64(i)])
	}
	return data, nil
}

func (d *allocationTestDevice) WriteBlocks(startBlock uint64, data []byte) error {
	if d.writeErr != nil {
		return d.writeErr
	}
	if len(data)%int(d.blockSize) != 0 {
		return errors.New("unaligned write to mock device")
	}
	count := uint64(len(data) / int(d.blockSize))
	if startBlock+count > d.blockCount {
		return errors.New("write outside mock device")
	}
	for i := uint64(0); i < count; i++ {
		start := int(i) * int(d.blockSize)
		end := start + int(d.blockSize)
		d.blocks[startBlock+i] = append([]byte(nil), data[start:end]...)
	}
	return nil
}

func TestAllocateAndGetEmptyDataBlock(t *testing.T) {
	fs, device := newAllocationTestFS(100000)
	sb, err := calculateSuperBlock(fs)
	if err != nil {
		t.Fatal(err)
	}

	if err := initializeBlockBitmap(sb, fs); err != nil {
		t.Fatalf("initialize block bitmap: %v", err)
	}
	block, err := allocateAndGetEmptyDataBlock(fs, sb)
	if err != nil {
		t.Fatalf("allocate: %v", err)
	}
	if block != sb.DataRegionStart {
		t.Fatalf("allocated block %d, want first free data block %d", block, sb.DataRegionStart)
	}

	bitmapBlockIndex := sb.BlockBitmapStart + block/(uint64(BLOCK_SIZE)*8)
	bitmap, err := fs.ReadBlocks(bitmapBlockIndex, 1)
	if err != nil {
		t.Fatalf("read updated bitmap: %v", err)
	}
	bitIndex := block % (uint64(BLOCK_SIZE) * 8)
	if bitmap[bitIndex/8]&(1<<(bitIndex%8)) == 0 {
		t.Fatalf("allocation bit for block %d was not set", block)
	}

	device.readErr = errors.New("allocation read failed")
	if _, err := allocateAndGetEmptyDataBlock(fs, sb); err == nil || !strings.Contains(err.Error(), "allocation read failed") {
		t.Fatalf("expected allocation read error, got %v", err)
	}

	device.readErr = nil
	fullBitmap := bytes.Repeat([]byte{0xff}, int(sb.BlockBitmapLength*uint64(BLOCK_SIZE)))
	if err := fs.WriteBlocks(sb.BlockBitmapStart, fullBitmap); err != nil {
		t.Fatalf("fill bitmap: %v", err)
	}
	if _, err := allocateAndGetEmptyDataBlock(fs, sb); err == nil {
		t.Fatal("expected no-room error")
	}

	if err := initializeBlockBitmap(sb, fs); err != nil {
		t.Fatalf("reset block bitmap: %v", err)
	}
	device.writeErr = errors.New("allocation write failed")
	if _, err := allocateAndGetEmptyDataBlock(fs, sb); err == nil || !strings.Contains(err.Error(), "allocation write failed") {
		t.Fatalf("expected allocation write error, got %v", err)
	}
}
