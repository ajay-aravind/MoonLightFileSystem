package fileSystem

import (
	"time"

	datamodels "github.com/ajay-aravind/MoonLightFileSystem/fileSystem/dataModels"
	"github.com/ajay-aravind/MoonLightFileSystem/fileSystem/fileSystemInterface"
)

type FileHandler struct {
	Fs          fileSystemInterface.IfileSystem
	Sb          datamodels.SuperBlock
	InodeNumber uint64
	Offset      uint32
	Generation  uint32
	Flags       uint32
	Closed      bool
}

// Close implements [IFileHandler].
func (fh FileHandler) Close() error {
	panic("unimplemented")
}

// Seek implements [IFileHandler].
func (fh FileHandler) Seek(offset int64, whence int) (int64, error) {
	panic("unimplemented")
}

func OpenFile(path string, Flags int) (IFileHandler, error) {
	fs, err := InitializeFileSystemBlock()
	sp := &datamodels.SuperBlock{}
	err = sp.Read(fs)
	if err != nil {
		return nil, err
	}

	fileInode := &datamodels.Inode{}
	fileInodeNumber, err := GetInodeForPath(fs, sp, path)
	if err != nil {
		return nil, err
	}

	err = fileInode.Read(fs, sp, fileInodeNumber)
	if err != nil {
		return nil, err
	}
	sb := datamodels.SuperBlock{}
	err = sb.Read(fs)
	if err != nil {
		return nil, err
	}
	return &FileHandler{
		Fs:          fs,
		Sb:          sb,
		InodeNumber: uint64(fileInodeNumber),
		Offset:      0,
		Generation:  uint32(fileInode.Generation),
		Flags:       uint32(Flags),
		Closed:      false,
	}, nil
}

// read n bytes in the buffer, from current position
// it may return less than n bytes, if the file doesn't have n bytes
// return eof error for the read call after offset reaches eof
// return error if read fails
func (fh *FileHandler) Read(p []byte) (n int, err error) {
	fileInode := &datamodels.Inode{}
	err = fileInode.Read(fh.Fs, &fh.Sb, uint32(fh.InodeNumber))
	if err != nil {
		return 0, err
	}

	blockBytes, err := fh.Fs.ReadBlocks(fileInode.DirectBlocks[0], 1)
	if err != nil {
		return 0, err
	}
	fileInode.ATime = time.Now().UnixMilli()
	err = fileInode.Write(fh.Fs, &fh.Sb, uint32(fh.InodeNumber))
	if err != nil {
		return 0, err
	}
	copy(p, blockBytes[0:fileInode.Size])
	return int(fileInode.Size), nil
}

// write n bytes from the buffer to file, offset starts from current position
// for now we don't have flush, so every write is a flush
func (fh *FileHandler) Write(p []byte) (n int, err error) {
	fileInode := &datamodels.Inode{}
	err = fileInode.Read(fh.Fs, &fh.Sb, uint32(fh.InodeNumber))
	if err != nil {
		return 0, err
	}

	dataBlockNumber, err := allocateAndGetEmptyDataBlock(fh.Fs, &fh.Sb)
	if err != nil {
		return 0, err
	}
	fileInode.DirectBlocks[0] = dataBlockNumber

	blockBytes, err := fh.Fs.ReadBlocks(fileInode.DirectBlocks[0], 1)
	if err != nil {
		return 0, err
	}

	copy(blockBytes[0:len(p)], p)
	err = fh.Fs.WriteBlocks(fileInode.DirectBlocks[0], blockBytes)
	if err != nil {
		return 0, err
	}

	fileInode.Size = uint64(len(p))
	fileInode.MTime = time.Now().UnixMilli()

	err = fileInode.Write(fh.Fs, &fh.Sb, uint32(fh.InodeNumber))
	if err != nil {
		return 0, err
	}

	return len(p), nil
}

// updates the cursor to the offset specified
// whence supports 3 options:
// start, current, end
// returns error if offset overflow the file limits
// func (fh *FileHandler) Seek(offset int64, whence int) (int64, error)

// // closes the file handler
// func (fh *FileHandler) Close() error
