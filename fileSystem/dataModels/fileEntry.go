package datamodels

import (
	"encoding/binary"
	"fmt"

	"github.com/ajay-aravind/MoonLightFileSystem/fileSystem/fileSystemInterface"
)

const (
	CURRENT_FOLDER_NAME      string = "."
	PARENT_FOLDER_NAME       string = ".."
	CURRENT_FOLDER_NAME_SIZE uint16 = 1
	PARENT_FOLDER_NAME_SIZE  uint16 = 2
	DELETED_INODE_NUMBER     uint64 = 0xFFFFFFFFFFFFFFFF
)

// file entry in directory
type FileEntry struct {
	InodeNumber  uint64 // 8 bytes
	FilenameSize uint16 // 2 bytes
	Filename     []byte
}

func (fe *FileEntry) Write(fs fileSystemInterface.IfileSystem, sb *SuperBlock, blockNumber uint64, existingFilesCount uint64) error {
	//if size is zero, write at 0th index
	if fs == nil {
		return fmt.Errorf("filesystem is nil")
	}
	if sb == nil {
		return fmt.Errorf("superblock is nil")
	}
	if sb.BlockSize == 0 {
		return fmt.Errorf("block size cannot be zero")
	}
	if sb.BlockSize != fs.BlockSize() {
		return fmt.Errorf("block size mismatch: superblock=%d, filesystem=%d",
			sb.BlockSize, fs.BlockSize())
	}
	if uint64(len(fe.Filename)) != uint64(fe.FilenameSize) {
		return fmt.Errorf("filename size mismatch: size=%d, filename length=%d",
			fe.FilenameSize, len(fe.Filename))
	}
	blockBytes, err := fs.ReadBlocks(blockNumber, 1)
	if err != nil {
		return err
	}
	if len(blockBytes) != int(sb.BlockSize) {
		return fmt.Errorf("invalid data block size: expected %d, got %d",
			sb.BlockSize, len(blockBytes))
	}

	//if size is n, read n entries
	byteOffset := 0
	for fileNameEndIndex := uint64(0); fileNameEndIndex < existingFilesCount; fileNameEndIndex++ {
		// if the remaining bytes are less than 10 bytes, we wouldn't have space to add any entry and we certainly
		// can't add a new entry now
		if byteOffset+10 > len(blockBytes) {
			return fmt.Errorf("No space available in this data block")
		}
		inodeNumber := binary.LittleEndian.Uint64(blockBytes[byteOffset : byteOffset+8])
		if inodeNumber == DELETED_INODE_NUMBER {
			return fmt.Errorf("cannot use a deleted entry to locate existing file entries")
		}
		byteOffset += 8 // skip inode bytes
		if byteOffset+2 > len(blockBytes) {
			return fmt.Errorf("invalid file entry: truncated filename size")
		}
		fileNameSize := binary.LittleEndian.Uint16(blockBytes[byteOffset : byteOffset+2])
		byteOffset += 2
		if fileNameSize > uint16(len(blockBytes)-byteOffset) {
			return fmt.Errorf("invalid file entry: filename exceeds data block")
		}
		byteOffset += int(fileNameSize)
	}

	//check if there is enough space in the block
	fileEntrySize := 10 + int(fe.FilenameSize)
	if byteOffset+int(fileEntrySize) <= int(sb.BlockSize) {
		// if there is enough space add entry and write block
		fileEntryBytes := make([]byte, fileEntrySize)
		binary.LittleEndian.PutUint64(fileEntryBytes[0:8], fe.InodeNumber)
		binary.LittleEndian.PutUint16(fileEntryBytes[8:10], fe.FilenameSize)
		fileNameStartIndex := 10
		fileNameEndIndex := 10 + fe.FilenameSize

		copy(fileEntryBytes[fileNameStartIndex:fileNameEndIndex], fe.Filename)
		copy(blockBytes[byteOffset:(byteOffset+int(fileEntrySize))], fileEntryBytes)
		err := fs.WriteBlocks(blockNumber, blockBytes)
		if err != nil {
			return err
		}
		// check if there is sapce to write a deleted entry
	} else if byteOffset+10 <= int(sb.BlockSize) {
		//write a deleted entry with filesize as remaining size
		fileNameSize := sb.BlockSize - (uint32(byteOffset) + 10)
		fileEntryBytes := make([]byte, 10+fileNameSize)
		fileEntrySize := fileNameSize + 10

		binary.LittleEndian.PutUint64(fileEntryBytes[0:8], DELETED_INODE_NUMBER)
		binary.LittleEndian.PutUint16(fileEntryBytes[8:10], uint16(fileNameSize))

		copy(fileEntryBytes[10:(fileNameSize+10)], make([]byte, fileNameSize))
		copy(blockBytes[byteOffset:(byteOffset+int(fileEntrySize))], fileEntryBytes)
		err := fs.WriteBlocks(blockNumber, blockBytes)
		if err != nil {
			return err
		}
		return fmt.Errorf("Not enough space to add the fileEntry")
	} else {
		//leave it alone, while traversing we should truncate such a tail where data at the end is less than minimum file entry i.e 10 bytes
		return fmt.Errorf("Not enough space to add the fileEntry")
	}
	return nil
}
