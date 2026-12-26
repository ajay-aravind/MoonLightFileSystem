package fileSystem

import (
	"fmt"

	"github.com/ajay-aravind/MoonLightFileSystem/fileSystem/blockdevice"
)

const (
	BLOCK_SIZE uint32 = 4096
)

type FileSystem struct {
	device     blockdevice.Device
	blockSize  uint32
	blockCount uint64
}

func InitializeFileSystemBlock() (*FileSystem, error) {
	diskDevice, err := blockdevice.OpenWindowsDisk(2)
	if err != nil {
		return nil, fmt.Errorf("opening disk: %w", err)
	}

	deviceBlockSize := diskDevice.BlockSize()

	if deviceBlockSize == 0 {
		diskDevice.Close()
		return nil, fmt.Errorf("device block size cannot be zero")
	}

	if BLOCK_SIZE%deviceBlockSize != 0 {
		diskDevice.Close()
		return nil, fmt.Errorf(
			"filesystem block size %d is not divisible by device block size %d",
			BLOCK_SIZE, deviceBlockSize,
		)
	}

	totalBytes := diskDevice.BlockCount() * uint64(deviceBlockSize)

	if totalBytes%uint64(BLOCK_SIZE) != 0 {
		diskDevice.Close()
		return nil, fmt.Errorf("disk capacity is not aligned to filesystem block size")
	}

	blockCount := totalBytes / uint64(BLOCK_SIZE)

	fsBlock := &FileSystem{
		device:     diskDevice,
		blockSize:  BLOCK_SIZE,
		blockCount: blockCount,
	}

	return fsBlock, nil
}

func (d *FileSystem) BlockSize() uint32 {
	return d.blockSize
}

func (d *FileSystem) BlockCount() uint64 {
	return d.blockCount
}

func (block *FileSystem) ReadBlocks(startBlock uint64, count uint32) ([]byte, error) {
	if count == 0 {
		return []byte{}, nil
	}

	// Validate filesystem block boundaries.
	if startBlock >= block.blockCount ||
		uint64(count) > block.blockCount-startBlock {
		return nil, fmt.Errorf("read outside disk bounds")
	}

	// Convert filesystem block coordinates into device block coordinates.
	offset := startBlock * uint64(block.blockSize)

	deviceBlockSize := uint64(block.device.BlockSize())

	deviceStartBlock := offset / deviceBlockSize
	deviceCount := uint64(count) * uint64(block.blockSize) / deviceBlockSize

	if deviceCount > uint64(^uint32(0)) {
		return nil, fmt.Errorf("read request exceeds device block count limit")
	}

	data, err := block.device.ReadBlocks(
		deviceStartBlock,
		uint32(deviceCount),
	)

	if err != nil {
		return nil, fmt.Errorf("device read failed: %w", err)
	}

	expectedSize := uint64(count) * uint64(block.blockSize)

	if uint64(len(data)) != expectedSize {
		return nil, fmt.Errorf(
			"unexpected read size: expected %d bytes, got %d",
			expectedSize, len(data),
		)
	}

	return data, nil
}

func (block *FileSystem) WriteBlocks(startBlock uint64, data []byte) error {

	if len(data) == 0 {
		return nil
	}

	// Data must contain complete filesystem blocks.
	if uint64(len(data))%uint64(block.blockSize) != 0 {
		return fmt.Errorf(
			"data size %d is not a multiple of block size %d",
			len(data), block.blockSize,
		)
	}

	count := uint64(len(data)) / uint64(block.blockSize)

	// Validate filesystem block boundaries.
	if startBlock >= block.blockCount ||
		count > block.blockCount-startBlock {
		return fmt.Errorf("write outside disk bounds")
	}

	offset := startBlock * uint64(block.blockSize)

	deviceBlockSize := uint64(block.device.BlockSize())
	deviceStartBlock := offset / deviceBlockSize

	err := block.device.WriteBlocks(deviceStartBlock, data)
	if err != nil {
		return fmt.Errorf("device write failed: %w", err)
	}

	return nil
}

func (block *FileSystem) Close() error {
	return block.device.Close()
}

func (block *FileSystem) Flush() error {
	return block.device.Flush()
}
