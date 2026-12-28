package datamodels

import (
	"bytes"
	"encoding/binary"
	"fmt"

	"github.com/ajay-aravind/MoonLightFileSystem/fileSystem/fileSystemInterface"
)

const (
	SUPER_BLOCK_NUMBER        uint64 = 0
	SUPER_BLOCK_LENGTH        uint32 = 1
	BACKUP_SUPER_BLOCK_LENGTH uint64 = 1 // this should always be same as SUPER_BLOCK_LENGTH
	SUPPORTED_VERSION         uint32 = 1
	EXPECTED_INODE_SIZE       uint32 = 128
)

var magic = [8]byte{
	0x7A, 0x77, 0x3F, 0x29,
}

type SuperBlock struct {
	Magic       [8]byte
	Version     uint32
	BlockSize   uint32
	TotalBlocks uint64
	FreeBlocks  uint64

	BlockBitmapStart  uint64
	BlockBitmapLength uint64

	InodeBitmapStart  uint64
	InodeBitmapLength uint64

	InodeTableStart  uint64
	InodeTableLength uint64

	DataRegionStart  uint64
	DataRegionLength uint64

	RootInodeNumber uint64
	InodeSize       uint32
	TotalInodes     uint64
}

type blockRegion struct {
	name   string
	start  uint64
	length uint64
}

func (sb *SuperBlock) Read(fsBlock fileSystemInterface.IfileSystem) error {
	if fsBlock == nil {
		return fmt.Errorf("filesystem is nil")
	}

	data, err := fsBlock.ReadBlocks(SUPER_BLOCK_NUMBER, SUPER_BLOCK_LENGTH)
	if err != nil {
		return err
	}

	expectedSize := int(fsBlock.BlockSize())

	if len(data) != expectedSize {
		return fmt.Errorf("invalid superblock size: expected %d, got %d",
			expectedSize, len(data))
	}

	if len(data) < 116 {
		return fmt.Errorf("superblock data is too small")
	}

	magicBytes := data[0:8]

	if !bytes.Equal(magicBytes, magic[:]) {
		return fmt.Errorf("not a MoonLight filesystem")
	}

	copy(sb.Magic[:], magicBytes)

	sb.Version = binary.LittleEndian.Uint32(data[8:12])
	sb.BlockSize = binary.LittleEndian.Uint32(data[12:16])
	sb.TotalBlocks = binary.LittleEndian.Uint64(data[16:24])
	sb.FreeBlocks = binary.LittleEndian.Uint64(data[24:32])

	sb.BlockBitmapStart = binary.LittleEndian.Uint64(data[32:40])
	sb.BlockBitmapLength = binary.LittleEndian.Uint64(data[40:48])

	sb.InodeBitmapStart = binary.LittleEndian.Uint64(data[48:56])
	sb.InodeBitmapLength = binary.LittleEndian.Uint64(data[56:64])

	sb.InodeTableStart = binary.LittleEndian.Uint64(data[64:72])
	sb.InodeTableLength = binary.LittleEndian.Uint64(data[72:80])

	sb.DataRegionStart = binary.LittleEndian.Uint64(data[80:88])
	sb.DataRegionLength = binary.LittleEndian.Uint64(data[88:96])

	sb.RootInodeNumber = binary.LittleEndian.Uint64(data[96:104])
	sb.InodeSize = binary.LittleEndian.Uint32(data[104:108])
	sb.TotalInodes = binary.LittleEndian.Uint64(data[108:116])

	if sb.BlockSize != fsBlock.BlockSize() {
		return fmt.Errorf("unsupported filesystem block size: %d", sb.BlockSize)
	}

	if sb.Version != 1 {
		return fmt.Errorf("unsupported filesystem version: %d", sb.Version)
	}

	if err := sb.Validate(fsBlock); err != nil {
		return fmt.Errorf("invalid superblock: %w", err)
	}

	return nil
}

func (sb *SuperBlock) Write(fsBlock fileSystemInterface.IfileSystem, blockNumber uint64) error {

	if fsBlock == nil {
		return fmt.Errorf("filesystem is nil")
	}

	if sb.BlockSize != fsBlock.BlockSize() {
		return fmt.Errorf("superblock block size mismatch")
	}

	if err := sb.Validate(fsBlock); err != nil {
		return fmt.Errorf("refusing to write invalid superblock: %w", err)
	}

	data := make([]byte, fsBlock.BlockSize())
	copy(data[0:8], magic[:])
	binary.LittleEndian.PutUint32(data[8:12], sb.Version)
	binary.LittleEndian.PutUint32(data[12:16], sb.BlockSize)
	binary.LittleEndian.PutUint64(data[16:24], sb.TotalBlocks)
	binary.LittleEndian.PutUint64(data[24:32], sb.FreeBlocks)
	binary.LittleEndian.PutUint64(data[32:40], sb.BlockBitmapStart)
	binary.LittleEndian.PutUint64(data[40:48], sb.BlockBitmapLength)

	binary.LittleEndian.PutUint64(data[48:56], sb.InodeBitmapStart)
	binary.LittleEndian.PutUint64(data[56:64], sb.InodeBitmapLength)

	binary.LittleEndian.PutUint64(data[64:72], sb.InodeTableStart)
	binary.LittleEndian.PutUint64(data[72:80], sb.InodeTableLength)

	binary.LittleEndian.PutUint64(data[80:88], sb.DataRegionStart)
	binary.LittleEndian.PutUint64(data[88:96], sb.DataRegionLength)

	binary.LittleEndian.PutUint64(data[96:104], sb.RootInodeNumber)
	binary.LittleEndian.PutUint32(data[104:108], sb.InodeSize)
	binary.LittleEndian.PutUint64(data[108:116], sb.TotalInodes)
	err := fsBlock.WriteBlocks(blockNumber, data)
	return err
}

func (sb *SuperBlock) Validate(fsBlock fileSystemInterface.IfileSystem) error {
	if fsBlock == nil {
		return fmt.Errorf("filesystem is nil")
	}
	// Basic validation
	if sb.Version != SUPPORTED_VERSION {
		return fmt.Errorf("unsupported filesystem version: %d", sb.Version)
	}

	if sb.BlockSize == 0 {
		return fmt.Errorf("block size cannot be zero")
	}

	if sb.BlockSize != fsBlock.BlockSize() {
		return fmt.Errorf("block size mismatch: superblock=%d, filesystem=%d",
			sb.BlockSize, fsBlock.BlockSize())
	}

	if sb.TotalBlocks == 0 {
		return fmt.Errorf("total blocks cannot be zero")
	}

	if sb.TotalBlocks != fsBlock.BlockCount() {
		return fmt.Errorf("disk size mismatch: superblock=%d, actual=%d",
			sb.TotalBlocks, fsBlock.BlockCount())
	}

	if sb.FreeBlocks > sb.TotalBlocks {
		return fmt.Errorf("free blocks cannot exceed total blocks")
	}

	if sb.InodeSize != EXPECTED_INODE_SIZE {
		return fmt.Errorf("unsupported inode size: %d", sb.InodeSize)
	}

	if sb.TotalInodes == 0 {
		return fmt.Errorf("total inodes cannot be zero")
	}

	if sb.RootInodeNumber >= sb.TotalInodes {
		return fmt.Errorf("root inode number is outside inode table")
	}

	// Check that all regions are within disk boundaries.
	regions := []blockRegion{
		{"superblock", SUPER_BLOCK_NUMBER, uint64(SUPER_BLOCK_LENGTH)},
		{"block bitmap", sb.BlockBitmapStart, sb.BlockBitmapLength},
		{"inode bitmap", sb.InodeBitmapStart, sb.InodeBitmapLength},
		{"inode table", sb.InodeTableStart, sb.InodeTableLength},
		{"data region", sb.DataRegionStart, sb.DataRegionLength},
		{"backup superblock", sb.TotalBlocks - 1, 1},
	}

	for _, region := range regions {
		if region.length == 0 {
			return fmt.Errorf("%s region cannot have zero length", region.name)
		}

		if region.start >= sb.TotalBlocks ||
			region.length > sb.TotalBlocks-region.start {
			return fmt.Errorf("%s region exceeds disk boundaries", region.name)
		}
	}

	// Check for overlapping regions.
	for i := 0; i < len(regions); i++ {
		for j := i + 1; j < len(regions); j++ {
			a := regions[i]
			b := regions[j]

			aEnd := a.start + a.length
			bEnd := b.start + b.length

			if a.start < bEnd && b.start < aEnd {
				return fmt.Errorf("%s overlaps with %s", a.name, b.name)
			}
		}
	}

	// Check block bitmap capacity.
	bitsPerBlock := uint64(sb.BlockSize) * 8
	requiredBitmapBlocks := (sb.TotalBlocks + bitsPerBlock - 1) / bitsPerBlock

	if sb.BlockBitmapLength < requiredBitmapBlocks {
		return fmt.Errorf("block bitmap is too small: need %d blocks, have %d",
			requiredBitmapBlocks, sb.BlockBitmapLength)
	}

	// Check inode bitmap capacity.
	requiredInodeBitmapBlocks := (sb.TotalInodes + bitsPerBlock - 1) / bitsPerBlock

	if sb.InodeBitmapLength < requiredInodeBitmapBlocks {
		return fmt.Errorf("inode bitmap is too small: need %d blocks, have %d",
			requiredInodeBitmapBlocks, sb.InodeBitmapLength)
	}

	// Check inode table capacity.
	inodeTableCapacity := (sb.InodeTableLength * uint64(sb.BlockSize)) /
		uint64(sb.InodeSize)

	if sb.TotalInodes > inodeTableCapacity {
		return fmt.Errorf("inode table is too small: need %d inodes, can store %d",
			sb.TotalInodes, inodeTableCapacity)
	}

	return nil
}

func (sb *SuperBlock) WriteBackup(fsBlock fileSystemInterface.IfileSystem) error {
	lastBlockIndex := (sb.TotalBlocks - 1)
	backUpSuperBlockIndex := lastBlockIndex - BACKUP_SUPER_BLOCK_LENGTH
	return sb.Write(fsBlock, backUpSuperBlockIndex)
}

func (sb *SuperBlock) Print() {
	if sb == nil {
		fmt.Println("SuperBlock: <nil>")
		return
	}
	fmt.Printf("SuperBlock: {Magic: % x,\n Version: %d,\n BlockSize: %d,\n TotalBlocks: %d,\n FreeBlocks: %d,\n "+
		"BlockBitmapStart: %d,\n BlockBitmapLength: %d,\n InodeBitmapStart: %d,\n InodeBitmapLength: %d,\n "+
		"InodeTableStart: %d,\n InodeTableLength: %d,\n DataRegionStart: %d,\n DataRegionLength: %d,\n "+
		"RootInodeNumber: %d,\n InodeSize: %d,\n TotalInodes: %d}\n",
		sb.Magic, sb.Version, sb.BlockSize, sb.TotalBlocks, sb.FreeBlocks,
		sb.BlockBitmapStart, sb.BlockBitmapLength, sb.InodeBitmapStart, sb.InodeBitmapLength,
		sb.InodeTableStart, sb.InodeTableLength, sb.DataRegionStart, sb.DataRegionLength,
		sb.RootInodeNumber, sb.InodeSize, sb.TotalInodes)
}
