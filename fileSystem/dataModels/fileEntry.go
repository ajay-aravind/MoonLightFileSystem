package datamodels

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
