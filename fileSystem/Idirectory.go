package fileSystem

// interface to help in
// creating,
// deleting,
// getting file metadata
// get list of files in directory
//
type IDirectory interface {
	// used to create file/directory
	// fails if path already exists
	CreateFile(path string, flags int8, Type int8) (bool, error)

	// used to open file for reading/writing
	OpenFile(path string) (IFileHandler, error)

	// used to delete file/directory
	// fails if the path is directory and it's not empty
	// fails if path doesn't exist
	DeleteFile(path string) (bool, error)

	// used to get file/directory metadata
	// fails if path doesn't exist
	GetFile(path string) (FileMetadata, error)

	// used to get list files exists in the directory
	// fails if path doesn't exist
	// fails if path is a file
	ListDirectoryFiles(path string) ([]FileMetadata, error)
}

type FileMetadata struct {
	Name         string
	Path         string
	Size         uint64
	LastModified int64
	Created      int64
	Type         uint8
	Flags        uint8
	Mode         uint16
}
