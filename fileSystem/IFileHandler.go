package fileSystem

type IFileHandler interface {
	// read n bytes in the buffer, from current position
	// it may return less than n bytes, if the file doesn't have n bytes
	// return eof error for the read call after offset reaches eof
	// return error if read fails
	Read(p []byte) (n int, err error)

	// write n bytes from the buffer to file, offset starts from current position
	// for now we don't have flush, so every write is a flush
	Write(p []byte) (n int, err error)

	// updates the cursor to the offset specified
	// whence supports 3 options:
	// start, current, end
	// returns error if offset overflow the file limits
	Seek(offset int64, whence int) (int64, error)

	// closes the file handler
	Close() error
}
