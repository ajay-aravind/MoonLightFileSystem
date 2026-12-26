package datamodels

import (
	"encoding/binary"
	"fmt"
	"math"

	"github.com/ajay-aravind/MoonLightFileSystem/fileSystem/fileSystemInterface"
)

const (
	INODE_TYPE_FILE      uint8  = 1
	INODE_TYPE_DIRECTORY uint8  = 2
	MAX_INODES_SUPPORTED uint32 = 1048576
	ROOT_INODE_NUMBER    uint32 = 0
)

type Inode struct {
	Type      uint8
	Flags     uint8
	Mode      uint16
	UID       uint32
	GID       uint32
	LinkCount uint32

	Size uint64 //gives us the size of file or no of files entries in directory

	ATime int64
	MTime int64
	CTime int64

	Generation uint64

	DirectBlocks   [6]uint64
	SingleIndirect uint64
	DoubleIndirect uint64
	TripleIndirect uint64
}

func (in *Inode) Write(fs fileSystemInterface.IfileSystem, sb *SuperBlock, inodeNumber uint32) error {
	if fs == nil {
		return fmt.Errorf("filesystem is nil")
	}
	if sb == nil {
		return fmt.Errorf("superblock is nil")
	}
	if sb.InodeSize == 0 {
		return fmt.Errorf("inode size cannot be zero")
	}
	if fs.BlockSize() == 0 {
		return fmt.Errorf("block size cannot be zero")
	}
	if sb.InodeSize < 128 {
		return fmt.Errorf("inode size is too small: %d", sb.InodeSize)
	}
	if fs.BlockSize() < sb.InodeSize {
		return fmt.Errorf("invalid inode block size: block size %d cannot store inode size %d",
			fs.BlockSize(), sb.InodeSize)
	}
	if uint64(inodeNumber) >= sb.TotalInodes {
		return fmt.Errorf("inode number %d is outside inode table", inodeNumber)
	}
	if uint64(inodeNumber) > math.MaxUint64/uint64(sb.InodeSize) {
		return fmt.Errorf("inode offset overflows uint64")
	}
	inodeOffset := uint64(inodeNumber) * uint64(sb.InodeSize)
	if sb.InodeTableLength > math.MaxUint64/uint64(fs.BlockSize()) {
		return fmt.Errorf("inode table capacity overflows uint64")
	}
	tableCapacity := sb.InodeTableLength * uint64(fs.BlockSize())
	if inodeOffset >= tableCapacity {
		return fmt.Errorf("inode number %d exceeds inode table capacity", inodeNumber)
	}
	inodeBytes := make([]byte, sb.InodeSize)
	// Type      uint8
	// Flags     uint8
	// Mode      uint16
	// UID       uint32
	// GID       uint32
	// LinkCount uint32

	inodeBytes[0] = in.Type
	inodeBytes[1] = in.Flags
	binary.LittleEndian.PutUint16(inodeBytes[2:4], in.Mode)
	binary.LittleEndian.PutUint32(inodeBytes[4:8], in.UID)
	binary.LittleEndian.PutUint32(inodeBytes[8:12], in.GID)
	binary.LittleEndian.PutUint32(inodeBytes[12:16], in.LinkCount)

	// Size uint64

	// ATime int64
	// MTime int64
	// CTime int64

	// Generation uint64

	binary.LittleEndian.PutUint64(inodeBytes[16:24], in.Size)
	binary.LittleEndian.PutUint64(inodeBytes[24:32], uint64(in.ATime))
	binary.LittleEndian.PutUint64(inodeBytes[32:40], uint64(in.MTime))
	binary.LittleEndian.PutUint64(inodeBytes[40:48], uint64(in.CTime))
	binary.LittleEndian.PutUint64(inodeBytes[48:56], in.Generation)

	// DirectBlocks   [6]uint64
	// SingleIndirect uint64
	// DoubleIndirect uint64
	// TripleIndirect uint64

	for i := 0; i < len(in.DirectBlocks); i++ {
		startIndex := 56 + (8 * i)
		endIndex := startIndex + 8

		binary.LittleEndian.PutUint64(inodeBytes[startIndex:endIndex], in.DirectBlocks[i])
	}

	binary.LittleEndian.PutUint64(inodeBytes[104:112], in.SingleIndirect)
	binary.LittleEndian.PutUint64(inodeBytes[112:120], in.DoubleIndirect)
	binary.LittleEndian.PutUint64(inodeBytes[120:128], in.TripleIndirect)

	inodeBlockBytes := sb.InodeTableStart + ((uint64(inodeNumber) * uint64(sb.InodeSize)) / uint64(fs.BlockSize()))

	inodeData, err := fs.ReadBlocks(inodeBlockBytes, 1)
	if err != nil {
		return err
	}

	if uint64(len(inodeData)) < uint64(fs.BlockSize()) {
		return fmt.Errorf("invalid inode block size: expected %d, got %d", fs.BlockSize(), len(inodeData))
	}

	inodeIndexStart := (uint64(inodeNumber) * uint64(sb.InodeSize)) % uint64(fs.BlockSize())
	inodeIndexEnd := inodeIndexStart + uint64(sb.InodeSize)

	if inodeIndexStart > uint64(len(inodeData)) ||
		inodeIndexEnd > uint64(len(inodeData)) {
		return fmt.Errorf("inode offset exceeds block size")
	}

	copy(inodeData[inodeIndexStart:inodeIndexEnd], inodeBytes)

	err = fs.WriteBlocks(inodeBlockBytes, inodeData)

	if err != nil {
		return err
	}

	return nil
}
