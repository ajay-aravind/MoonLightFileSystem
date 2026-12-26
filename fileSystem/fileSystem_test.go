package fileSystem

import (
	"bytes"
	"testing"

	"github.com/ajay-aravind/MoonLightFileSystem/fileSystem/blockdevice"
)

type MockDevice struct {
	blockSize  uint32
	blockCount uint64

	readCalls  int
	writeCalls int

	lastReadStartBlock  uint64
	lastReadCount       uint32
	lastWriteStartBlock uint64
	lastWriteData       []byte

	readResult []byte
	readErr    error
	writeErr   error
	flushErr   error
	closeErr   error
}

var _ blockdevice.Device = (*MockDevice)(nil)

func NewMockDevice(blockSize uint32, blockCount uint64) *MockDevice {
	return &MockDevice{
		blockSize:  blockSize,
		blockCount: blockCount,
	}
}

func (m *MockDevice) BlockSize() uint32 {
	return m.blockSize
}

func (m *MockDevice) BlockCount() uint64 {
	return m.blockCount
}

func (m *MockDevice) ReadBlocks(startBlock uint64, count uint32) ([]byte, error) {
	m.readCalls++
	m.lastReadStartBlock = startBlock
	m.lastReadCount = count

	if m.readErr != nil {
		return nil, m.readErr
	}

	return m.readResult, nil
}

func (m *MockDevice) WriteBlocks(startBlock uint64, data []byte) error {
	m.writeCalls++
	m.lastWriteStartBlock = startBlock
	m.lastWriteData = append([]byte(nil), data...)

	return m.writeErr
}

func (m *MockDevice) Flush() error {
	return m.flushErr
}

func (m *MockDevice) Close() error {
	return m.closeErr
}

// Helper to construct a filesystem block without opening a real disk.
func newTestFileSystemBlock(device *MockDevice, blockCount uint64) *FileSystem {
	return &FileSystem{
		device:     device,
		blockSize:  BLOCK_SIZE,
		blockCount: blockCount,
	}
}

func TestFileSystemBlockReadBlocks(t *testing.T) {
	const fsBlockCount = uint64(100)

	tests := []struct {
		name            string
		startBlock      uint64
		count           uint32
		wantErr         bool
		wantDeviceCall  bool
		wantDeviceStart uint64
		wantDeviceCount uint32
	}{
		{
			name:            "read one block",
			startBlock:      5,
			count:           1,
			wantDeviceCall:  true,
			wantDeviceStart: 40,
			wantDeviceCount: 8,
		},
		{
			name:            "read multiple blocks",
			startBlock:      3,
			count:           2,
			wantDeviceCall:  true,
			wantDeviceStart: 24,
			wantDeviceCount: 16,
		},
		{
			name:            "read last block",
			startBlock:      99,
			count:           1,
			wantDeviceCall:  true,
			wantDeviceStart: 792,
			wantDeviceCount: 8,
		},
		{
			name:       "zero count",
			startBlock: 10,
			count:      0,
		},
		{
			name:       "start at block count",
			startBlock: 100,
			count:      1,
			wantErr:    true,
		},
		{
			name:       "start beyond block count",
			startBlock: 101,
			count:      1,
			wantErr:    true,
		},
		{
			name:       "count exceeds remaining blocks",
			startBlock: 99,
			count:      2,
			wantErr:    true,
		},
		{
			name:       "read beyond disk",
			startBlock: 0,
			count:      101,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			device := NewMockDevice(512, 800)
			device.readResult = make([]byte, int(tt.count)*int(BLOCK_SIZE))

			fs := newTestFileSystemBlock(device, fsBlockCount)

			result, err := fs.ReadBlocks(tt.startBlock, tt.count)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.wantDeviceCall {
				if device.readCalls != 1 {
					t.Fatalf("expected 1 device read call, got %d", device.readCalls)
				}

				if device.lastReadStartBlock != tt.wantDeviceStart {
					t.Errorf("device start block: expected %d, got %d",
						tt.wantDeviceStart, device.lastReadStartBlock)
				}

				if device.lastReadCount != tt.wantDeviceCount {
					t.Errorf("device read count: expected %d, got %d",
						tt.wantDeviceCount, device.lastReadCount)
				}

				expectedSize := int(tt.count) * int(BLOCK_SIZE)
				if len(result) != expectedSize {
					t.Errorf("result size: expected %d, got %d",
						expectedSize, len(result))
				}
			} else {
				if device.readCalls != 0 {
					t.Errorf("expected no device read calls, got %d", device.readCalls)
				}

				if !tt.wantErr && len(result) != 0 {
					t.Errorf("expected empty result for zero count, got %d bytes", len(result))
				}
			}
		})
	}
}

func TestFileSystemBlockWriteBlocks(t *testing.T) {
	const fsBlockCount = uint64(100)

	tests := []struct {
		name            string
		startBlock      uint64
		dataSize        int
		wantErr         bool
		wantDeviceCall  bool
		wantDeviceStart uint64
	}{
		{
			name:            "write one block",
			startBlock:      5,
			dataSize:        4096,
			wantDeviceCall:  true,
			wantDeviceStart: 40,
		},
		{
			name:            "write multiple blocks",
			startBlock:      3,
			dataSize:        3 * 4096,
			wantDeviceCall:  true,
			wantDeviceStart: 24,
		},
		{
			name:            "write last block",
			startBlock:      99,
			dataSize:        4096,
			wantDeviceCall:  true,
			wantDeviceStart: 792,
		},
		{
			name:       "zero length write",
			startBlock: 10,
			dataSize:   0,
		},
		{
			name:       "start at block count",
			startBlock: 100,
			dataSize:   4096,
			wantErr:    true,
		},
		{
			name:       "start beyond block count",
			startBlock: 101,
			dataSize:   4096,
			wantErr:    true,
		},
		{
			name:       "write exceeds remaining blocks",
			startBlock: 99,
			dataSize:   2 * 4096,
			wantErr:    true,
		},
		{
			name:       "write exceeds entire disk",
			startBlock: 0,
			dataSize:   101 * 4096,
			wantErr:    true,
		},
		{
			name:       "data smaller than one block",
			startBlock: 10,
			dataSize:   100,
			wantErr:    true,
		},
		{
			name:       "data not aligned to block size",
			startBlock: 10,
			dataSize:   4097,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			device := NewMockDevice(512, 800)
			fs := newTestFileSystemBlock(device, fsBlockCount)

			data := bytes.Repeat([]byte{0xAB}, tt.dataSize)

			err := fs.WriteBlocks(tt.startBlock, data)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.wantDeviceCall {
				if device.writeCalls != 1 {
					t.Fatalf("expected 1 device write call, got %d", device.writeCalls)
				}

				if device.lastWriteStartBlock != tt.wantDeviceStart {
					t.Errorf("device start block: expected %d, got %d",
						tt.wantDeviceStart, device.lastWriteStartBlock)
				}

				if !bytes.Equal(device.lastWriteData, data) {
					t.Error("device received data different from the data passed to FileSystemBlock")
				}
			} else {
				if device.writeCalls != 0 {
					t.Errorf("expected no device write calls, got %d", device.writeCalls)
				}
			}
		})
	}
}
