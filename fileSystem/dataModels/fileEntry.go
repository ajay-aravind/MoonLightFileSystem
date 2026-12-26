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

	blockBytes, err := fs.ReadBlocks(blockNumber, 1)
	if err != nil {
		return err
	}

	//if size is n, read n entries
	byteOffset := 0
	for fileNameEndIndex := uint64(0); fileNameEndIndex < existingFilesCount; fileNameEndIndex++ {
		// if the remaining bytes are less than 10 bytes, we wouldn't have space to add any entry and we certainly
		// can't add a new entry now
		if byteOffset+10 < int(sb.BlockSize) {
			byteOffset += 8 // skip inode bytes
			fileNameSize := binary.LittleEndian.Uint16(blockBytes[byteOffset : byteOffset+2])
			byteOffset += 2                 // skil filename size bytes
			byteOffset += int(fileNameSize) // skip file name bytes
		} else {
			return fmt.Errorf("No space available in this data block")
		}
	}

	//check if there is enough space in the block
	fileEntrySize := 10 + fe.FilenameSize
	if byteOffset+int(fileEntrySize) <= int(sb.BlockSize) {
		// if there is enough space add entry and write block
		fileEntryBytes := make([]byte, fileEntrySize)
		binary.LittleEndian.AppendUint64(fileEntryBytes[0:8], fe.InodeNumber)
		binary.LittleEndian.AppendUint16(fileEntryBytes[8:10], fe.FilenameSize)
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

		binary.LittleEndian.AppendUint64(fileEntryBytes[0:8], DELETED_INODE_NUMBER)
		binary.LittleEndian.AppendUint16(fileEntryBytes[8:10], uint16(fileNameSize))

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
