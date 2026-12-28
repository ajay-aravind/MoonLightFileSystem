package fileSystem

import (
	"errors"
	"fmt"

	datamodels "github.com/ajay-aravind/MoonLightFileSystem/fileSystem/dataModels"
	"github.com/ajay-aravind/MoonLightFileSystem/fileSystem/fileSystemInterface"
)

const (
	MAX_FILE_NAME_SIZE = 100
)

type Directory struct {
	Fs fileSystemInterface.IfileSystem
	Sb *datamodels.SuperBlock
}

// 	// used to create file/directory
// 	// fails if path already exists

func (dr *Directory) CreateFile(path string, Type uint8) (bool, error) {
	// for now we create files in root directory only

	validateFilename(path)
	//todo find inode number from the path
	directoryEntry := &datamodels.FileEntry{
		InodeNumber:  1,
		FileNameSize: uint16(len(path)),
		Filename:     []byte(path),
	}

	directoryInode := &datamodels.Inode{}
	err := directoryInode.Read(dr.Fs, dr.Sb, 0)
	if err != nil {
		return false, err
	}

	directoryInode.Print()

	//todo: retry with next datablock if the first one is filled
	dataBlockNumber := directoryInode.DirectBlocks[0]
	fmt.Println("datablocknumber:", dataBlockNumber)

	err = directoryEntry.Write(dr.Fs, dr.Sb, dataBlockNumber, directoryInode.Size)
	if err != nil {
		return false, err
	}

	directoryInode.Size++
	err = directoryInode.Write(dr.Fs, dr.Sb, 0)
	if err != nil {
		return false, err
	}

	return true, nil
}

// // used to open file for reading/writing
func OpenFile(path string) (IFileHandler, error) {
	return nil, nil
}

func DeleteFile(path string) (bool, error) {
	return false, nil
}

// // used to get file/directory metadata
// // fails if path doesn't exist
func GetFile(path string) (*FileMetadata, error) {
	return nil, nil
}

// // used to get list files exists in the directory
// // fails if path doesn't exist
// // fails if path is a file
func ListDirectoryFiles(path string) ([]*FileMetadata, error) {
	return nil, nil
}

func validateFilename(name string) error {
	if len(name) == 0 {
		return errors.New("filename cannot be empty")
	}

	if len(name) > MAX_FILE_NAME_SIZE {
		return errors.New("filename exceeds 100 characters")
	}

	for _, ch := range name {
		if !((ch >= 'a' && ch <= 'z') ||
			(ch >= 'A' && ch <= 'Z') ||
			(ch >= '0' && ch <= '9') ||
			ch == '_' || ch == '-') {
			return fmt.Errorf("invalid character: %c", ch)
		}
	}

	return nil
}
