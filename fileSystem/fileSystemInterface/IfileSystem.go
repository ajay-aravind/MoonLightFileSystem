package fileSystemInterface

type IfileSystem interface {
	ReadBlocks(startBlock uint64, count uint32) ([]byte, error)
	WriteBlocks(startBlock uint64, data []byte) error

	BlockSize() uint32
	BlockCount() uint64

	Flush() error
	Close() error
}
