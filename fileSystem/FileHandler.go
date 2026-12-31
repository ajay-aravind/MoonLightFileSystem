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

func OpenFile(path string, Flags int) (*FileHandler, error) {
	fs, err := InitializeFileSystemBlock()
	inodeNumber := 0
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
		InodeNumber: uint64(inodeNumber),
		Offset:      0,
		Generation:  0,
		Flags:       uint32(Flags),
		Closed:      false,
	}, nil
}

// read n bytes in the buffer, from current position
// it may return less than n bytes, if the file doesn't have n bytes
// return eof error for the read call after offset reaches eof
// return error if read fails
func (fh *FileHandler) Read(p []byte) (n int, err error) {
	return 0, nil
}

// write n bytes from the buffer to file, offset starts from current position
// for now we don't have flush, so every write is a flush
func (fh *FileHandler) Write(p []byte) (n int, err error) {
	fileInode := &datamodels.Inode{}
	err = fileInode.Read(fh.Fs, &fh.Sb, uint32(fh.InodeNumber))
	if err != nil {
		return 0, err
	}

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

	return len(p), nil
}

// updates the cursor to the offset specified
// whence supports 3 options:
// start, current, end
// returns error if offset overflow the file limits
func (fh *FileHandler) Seek(offset int64, whence int) (int64, error)

// closes the file handler
func (fh *FileHandler) Close() error
