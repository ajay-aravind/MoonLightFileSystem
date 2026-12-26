package fileSystem

type Ifiles interface {
	CreateFile(fileName string, path string, flags int8, Type int8) (fileHandler, error)
	// OpenFile()
}

type fileHandler struct {
	inodeNumber uint64
}
