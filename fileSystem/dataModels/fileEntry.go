package datamodels

import (
	"bytes"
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
	FileNameSize uint16 // 2 bytes
	Filename     []byte
}

func (fe *FileEntry) Write(fs fileSystemInterface.IfileSystem, sb *SuperBlock, dataBlockNumber uint64, existingFilesCount uint64) error {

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
	if uint64(len(fe.Filename)) != uint64(fe.FileNameSize) {
		return fmt.Errorf("filename size mismatch: size=%d, filename length=%d",
			fe.FileNameSize, len(fe.Filename))
	}

	//if size is zero, write at 0th index

	blockBytes, err := fs.ReadBlocks(dataBlockNumber, 1)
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
	fileEntrySize := 10 + fe.FileNameSize
	if byteOffset+int(fileEntrySize) <= int(sb.BlockSize) {
		// if there is enough space add entry and write block
		fileEntryBytes := make([]byte, fileEntrySize)
		binary.LittleEndian.PutUint64(fileEntryBytes[0:8], fe.InodeNumber)
		binary.LittleEndian.PutUint16(fileEntryBytes[8:10], fe.FileNameSize)
		fileNameStartIndex := 10
		fileNameEndIndex := 10 + fe.FileNameSize

		copy(fileEntryBytes[fileNameStartIndex:fileNameEndIndex], fe.Filename)
		copy(blockBytes[byteOffset:(byteOffset+int(fileEntrySize))], fileEntryBytes)
		err := fs.WriteBlocks(dataBlockNumber, blockBytes)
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
		err := fs.WriteBlocks(dataBlockNumber, blockBytes)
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

func (fe *FileEntry) Read(fs fileSystemInterface.IfileSystem, blockNumber uint64, fileName []byte) error {
	blockBytes, err := fs.ReadBlocks(blockNumber, 1)
	if err != nil {
		return err
	}

	//if size is n, read n entries
	byteOffset := 0
	for {
		// if the remaining bytes are less than 10 bytes, we wouldn't have space to add any entry and we certainly
		// can't add a new entry now
		if byteOffset+10 < int(fs.BlockSize()) {
			inodeNumber := binary.LittleEndian.Uint64(blockBytes[byteOffset : byteOffset+8])
			byteOffset += 8
			fileNameSize := binary.LittleEndian.Uint16(blockBytes[byteOffset : byteOffset+2])
			byteOffset += 2
			fileNameBytes := blockBytes[byteOffset : byteOffset+int(fileNameSize)]
			if bytes.Equal(fileNameBytes, fileName) {
				fe.InodeNumber = inodeNumber
				fe.FileNameSize = fileNameSize
				fe.Filename = fileNameBytes
				break
			} else {
				byteOffset += int(fileNameSize)
			}
		} else {
			return fmt.Errorf("File entry not found in the datablock")
		}
	}
	return nil
}

func ReadAllFileEntriesInBlock(fs fileSystemInterface.IfileSystem, blockNumber uint64, totalFiles uint32, filesSoFar uint32) ([]*FileEntry, error) {

	blockBytes, err := fs.ReadBlocks(blockNumber, 1)
	if err != nil {
		return nil, err
	}
	var fileEntries []*FileEntry

	byteOffset := 0
	for {
		// if the remaining bytes are less than 10 bytes, we wouldn't have space to add an entry
		if byteOffset+10 < int(fs.BlockSize()) && filesSoFar < totalFiles {
			inodeNumber := binary.LittleEndian.Uint64(blockBytes[byteOffset : byteOffset+8])
			byteOffset += 8
			fileNameSize := binary.LittleEndian.Uint16(blockBytes[byteOffset : byteOffset+2])
			byteOffset += 2
			fileNameBytes := blockBytes[byteOffset : byteOffset+int(fileNameSize)]
			if inodeNumber != DELETED_INODE_NUMBER {
				fe := &FileEntry{}
				fe.InodeNumber = inodeNumber
				fe.FileNameSize = fileNameSize
				fe.Filename = fileNameBytes
				fileEntries = append(fileEntries, fe)
				filesSoFar++
			}
			byteOffset += int(fileNameSize)
		} else {
			break
		}
	}
	return fileEntries, nil
}

func RemoveFileEntry(fs fileSystemInterface.IfileSystem, fileName []byte, blockNumber uint64, totalFiles uint32) (bool, error) {
	blockBytes, err := fs.ReadBlocks(blockNumber, 1)
	if err != nil {
		return false, err
	}

	byteOffset := 0
	fileCount := uint32(0)
	for {
		// if the remaining bytes are less than 10 bytes, we wouldn't have space to add any entry
		if byteOffset+10 < int(fs.BlockSize()) && fileCount < totalFiles {
			inodeNumber := binary.LittleEndian.Uint64(blockBytes[byteOffset : byteOffset+8])
			byteOffset += 8
			fileNameSize := binary.LittleEndian.Uint16(blockBytes[byteOffset : byteOffset+2])
			byteOffset += 2
			fileNameBytes := blockBytes[byteOffset : byteOffset+int(fileNameSize)]
			if bytes.Equal(fileNameBytes, fileName) && inodeNumber != DELETED_INODE_NUMBER {
				binary.LittleEndian.PutUint64(blockBytes[byteOffset-10:byteOffset-2], DELETED_INODE_NUMBER)
				fs.WriteBlocks(blockNumber, blockBytes)
				return true, nil
			} else if inodeNumber == DELETED_INODE_NUMBER {
				byteOffset += int(fileNameSize)
			} else {
				fileCount++
				byteOffset += int(fileNameSize)
			}
		} else {
			return false, fmt.Errorf("File entry not found in the datablock")
		}
	}
}

// Print writes the file entry fields to standard output for debugging.
func (fe *FileEntry) Print() {
	if fe == nil {
		fmt.Println("FileEntry: <nil>")
		return
	}
	fmt.Printf("FileEntry: {InodeNumber: %d,\n FilenameSize: %d,\n Filename: %q,\n FilenameBytes: % x}\n",
		fe.InodeNumber, fe.FileNameSize, fe.Filename, fe.Filename)
}
