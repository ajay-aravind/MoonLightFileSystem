package fileSystem

import (
	"errors"
	"fmt"
	"time"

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

	directoryInode := &datamodels.Inode{}
	err := directoryInode.Read(dr.Fs, dr.Sb, 0)
	if err != nil {
		return false, err
	}

	directoryInode.Print()

	// check if the file already exists
	fileEntryList, err := dr.getFileEntryList(directoryInode)

	if err != nil {
		return false, err
	}

	for _, fileEntry := range fileEntryList {
		if string(fileEntry.Filename) == path {
			return false, fmt.Errorf("File already exists:", path)
		}
	}

	//allocate inode number
	fileInodeNumber, err := allocateAndGetInodeNumber(dr.Fs, dr.Sb)
	if err != nil {
		return false, err
	}

	fileInode := &datamodels.Inode{
		Type:           Type,
		Flags:          0,
		Mode:           0,
		UID:            0,
		GID:            0,
		LinkCount:      1,
		Size:           0,
		ATime:          time.Now().UnixMilli(),
		MTime:          time.Now().UnixMilli(),
		CTime:          time.Now().UnixMilli(),
		Generation:     0,
		DirectBlocks:   [6]uint64{},
		SingleIndirect: 0,
		DoubleIndirect: 0,
		TripleIndirect: 0,
	}
	err = fileInode.Write(dr.Fs, dr.Sb, uint32(fileInodeNumber))
	if err != nil {
		return false, err
	}

	// optional: allocate datablock, may be we can do it, while writing to a file

	//todo find inode number from the path
	fileEntry := &datamodels.FileEntry{
		InodeNumber:  fileInodeNumber,
		FileNameSize: uint16(len(path)),
		Filename:     []byte(path),
	}

	//todo: retry with next datablock if the first one is filled
	dataBlockNumber := directoryInode.DirectBlocks[0]
	fmt.Println("datablocknumber:", dataBlockNumber)

	err = fileEntry.Write(dr.Fs, dr.Sb, dataBlockNumber, directoryInode.Size)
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

func (dr *Directory) DeleteFile(path string) (bool, error) {

	//find file inode
	// get it's parent inode
	directoryInode := &datamodels.Inode{}
	err := directoryInode.Read(dr.Fs, dr.Sb, 0)
	if err != nil {
		return false, err
	}

	directoryInode.Print()
	// remove file entry
	isFileEntryDeleted, err := datamodels.RemoveFileEntry(dr.Fs, []byte(path), directoryInode.DirectBlocks[0], uint32(directoryInode.Size))
	if err != nil {
		return isFileEntryDeleted, err
	}

	// decrease size
	directoryInode.Size -= 1
	directoryInode.Write(dr.Fs, dr.Sb, 0)
	// free up inode in inode bitmap
	// todo: do it after inode is allocated
	// free up it's blocks in block bitmap
	//todo: do it after block is allocated for file
	//optional: zero all the datablocks and inode
	return false, nil
}

// // used to get file/directory metadata
// // fails if path doesn't exist
func GetFile(path string) (*datamodels.FileMetadata, error) {
	return nil, nil
}

// // used to get list files exists in the directory
// // fails if path doesn't exist
// // fails if path is a file
func (dr *Directory) ListDirectoryFiles(path string) ([]*datamodels.FileMetadata, error) {

	//todo: do path resolution
	directoryInode := &datamodels.Inode{}
	err := directoryInode.Read(dr.Fs, dr.Sb, 0)
	if err != nil {
		return nil, err
	}

	// directoryInode.Print()

	//todo: retry with next datablock if the first one is filled
	var fileEntries []*datamodels.FileEntry
	dataBlockNumber := 0

	//todo: we are still looking for direct data blocks for file entries
	for fileCount := uint64(0); fileCount < directoryInode.Size; {
		fmt.Println("datablocknumber:", dataBlockNumber)
		fileEntriesOfSingleBlock, err := datamodels.ReadAllFileEntriesInBlock(dr.Fs, directoryInode.DirectBlocks[dataBlockNumber], uint32(directoryInode.Size), 0)
		if err != nil {
			return nil, err
		}
		fileEntries = append(fileEntries, fileEntriesOfSingleBlock...)
		fileCount += uint64(len(fileEntriesOfSingleBlock))
		dataBlockNumber += 1
	}

	var inodeList []*datamodels.Inode
	var fileMetadaList []*datamodels.FileMetadata

	for _, fileEntry := range fileEntries {
		inode := &datamodels.Inode{}
		err = inode.Read(dr.Fs, dr.Sb, uint32(fileEntry.InodeNumber))
		if err != nil {
			return nil, err
		}
		inodeList = append(inodeList, inode)
		fileMetada := &datamodels.FileMetadata{
			Name:         string(fileEntry.Filename),
			Path:         string(fileEntry.Filename),
			Size:         inode.Size,
			LastModified: inode.MTime,
			Created:      inode.CTime,
			Type:         inode.Type,
			Flags:        inode.Flags,
			Mode:         inode.Mode,
		}

		fileMetadaList = append(fileMetadaList, fileMetada)
	}

	return fileMetadaList, nil
}

func (dr *Directory) getFileEntryList(directoryInode *datamodels.Inode) ([]*datamodels.FileEntry, error) {
	var fileEntries []*datamodels.FileEntry
	dataBlockNumber := 0

	//todo: we are still looking for direct data blocks for file entries
	for fileCount := uint64(0); fileCount < directoryInode.Size; {
		fmt.Println("datablocknumber:", dataBlockNumber)
		fileEntriesOfSingleBlock, err := datamodels.ReadAllFileEntriesInBlock(dr.Fs, directoryInode.DirectBlocks[dataBlockNumber], uint32(directoryInode.Size), 0)
		if err != nil {
			return nil, err
		}
		fileEntries = append(fileEntries, fileEntriesOfSingleBlock...)
		fileCount += uint64(len(fileEntriesOfSingleBlock))
		dataBlockNumber += 1
	}
	return fileEntries, nil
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
