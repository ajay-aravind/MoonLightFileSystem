package datamodels

import (
	"encoding/binary"
	"fmt"
	"math"
	"time"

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

	ATime int64 //Access time; When the file content was last accessed
	MTime int64 //Modification Time; When the file content was last modified
	CTime int64 //Creation Time; When the Inode is created

	Generation uint64

	DirectBlocks   [6]uint64
	SingleIndirect uint64
	DoubleIndirect uint64
	TripleIndirect uint64
}

func (in *Inode) Write(fs fileSystemInterface.IfileSystem, sb *SuperBlock, inodeNumber uint32) error {

	if uint64(inodeNumber) >= sb.TotalInodes {
		return fmt.Errorf("inode number %d is outside inode table", inodeNumber)
	}
	if uint64(inodeNumber) > math.MaxUint64/uint64(sb.InodeSize) {
		return fmt.Errorf("inode offset overflows uint64")
	}

	if sb.InodeSize < 128 {
		return fmt.Errorf("inode size is too small: %d", sb.InodeSize)
	}
	if inodeNumber > uint32(sb.InodeTableLength) {
		return fmt.Errorf("exceeds inode table capacity")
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

	inodeBlockNumber := sb.InodeTableStart + uint64((inodeNumber*sb.InodeSize)/fs.BlockSize())

	inodeData, err := fs.ReadBlocks(inodeBlockNumber, 1)
	if err != nil {
		return err
	}

	inodeIndexStart := ((inodeNumber * sb.InodeSize) % fs.BlockSize())
	inodeIndexEnd := inodeIndexStart + sb.InodeSize

	copy(inodeData[inodeIndexStart:inodeIndexEnd], inodeBytes)

	err = fs.WriteBlocks(inodeBlockNumber, inodeData)

	if err != nil {
		return err
	}

	return nil
}

func (in *Inode) Read(fs fileSystemInterface.IfileSystem, sb *SuperBlock, inodeNumber uint32) error {
	inodeBlockNumber := sb.InodeTableStart + uint64((inodeNumber*sb.InodeSize)/fs.BlockSize())

	inodeBlockData, err := fs.ReadBlocks(inodeBlockNumber, 1)
	if err != nil {
		return err
	}

	inodeIndexStart := ((inodeNumber * sb.InodeSize) % fs.BlockSize())

	in.Type = inodeBlockData[inodeIndexStart]
	in.Flags = inodeBlockData[inodeIndexStart+1]
	in.Mode = binary.LittleEndian.Uint16(inodeBlockData[inodeIndexStart+2 : inodeIndexStart+4])
	in.UID = binary.LittleEndian.Uint32(inodeBlockData[inodeIndexStart+4 : inodeIndexStart+8])
	in.GID = binary.LittleEndian.Uint32(inodeBlockData[inodeIndexStart+8 : inodeIndexStart+12])
	in.LinkCount = binary.LittleEndian.Uint32(inodeBlockData[inodeIndexStart+12 : inodeIndexStart+16])
	in.Size = binary.LittleEndian.Uint64(inodeBlockData[inodeIndexStart+16 : inodeIndexStart+24])
	in.ATime = int64(binary.LittleEndian.Uint64(inodeBlockData[inodeIndexStart+24 : inodeIndexStart+32]))
	in.MTime = int64(binary.LittleEndian.Uint64(inodeBlockData[inodeIndexStart+32 : inodeIndexStart+40]))
	in.CTime = int64(binary.LittleEndian.Uint64(inodeBlockData[inodeIndexStart+40 : inodeIndexStart+48]))
	in.Generation = binary.LittleEndian.Uint64(inodeBlockData[inodeIndexStart+48 : inodeIndexStart+56])

	for i := 0; i < 6; i++ {
		startIndex := int(inodeIndexStart) + 56 + (8 * i)
		endIndex := startIndex + 8
		in.DirectBlocks[i] = binary.LittleEndian.Uint64(inodeBlockData[startIndex:endIndex])
	}

	in.SingleIndirect = binary.LittleEndian.Uint64(inodeBlockData[inodeIndexStart+104 : inodeIndexStart+112])
	in.DoubleIndirect = binary.LittleEndian.Uint64(inodeBlockData[inodeIndexStart+112 : inodeIndexStart+120])
	in.TripleIndirect = binary.LittleEndian.Uint64(inodeBlockData[inodeIndexStart+120 : inodeIndexStart+128])
	return nil
}

// Print writes the inode fields to standard output for debugging.
func (in *Inode) Print() {
	if in == nil {
		fmt.Println("Inode: <nil>")
		return
	}
	inodeType := "Unknown"
	switch in.Type {
	case 1:
		inodeType = "File"
	case 2:
		inodeType = "Directory"
	}

	fmt.Printf("Inode: {\n")
	fmt.Printf("  Type: %s,\n", inodeType)
	fmt.Printf("  Flags: %d,\n", in.Flags)
	fmt.Printf("  Mode: %d,\n", in.Mode)
	fmt.Printf("  UID: %d,\n", in.UID)
	fmt.Printf("  GID: %d,\n", in.GID)
	fmt.Printf("  LinkCount: %d,\n", in.LinkCount)
	fmt.Printf("  Size: %d,\n", in.Size)
	fmt.Printf("  ATime: %s,\n", time.UnixMilli(in.ATime).Format(time.RFC3339))
	fmt.Printf("  MTime: %s,\n", time.UnixMilli(in.MTime).Format(time.RFC3339))
	fmt.Printf("  CTime: %s,\n", time.UnixMilli(in.CTime).Format(time.RFC3339))
	fmt.Printf("  Generation: %d,\n", in.Generation)
	fmt.Printf("  DirectBlocks: %v,\n", in.DirectBlocks)
	fmt.Printf("  SingleIndirect: %d,\n", in.SingleIndirect)
	fmt.Printf("  DoubleIndirect: %d,\n", in.DoubleIndirect)
	fmt.Printf("  TripleIndirect: %d\n", in.TripleIndirect)
	fmt.Println("}")
}
