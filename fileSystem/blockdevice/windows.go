package blockdevice

import (
	"fmt"
	"os"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	ioctlDiskGetDriveGeometry = 0x00070000
	ioctlDiskGetLengthInfo    = 0x0007405C
)

type WindowsDevice struct {
	file       *os.File
	blockSize  uint32
	blockCount uint64
	mu         sync.Mutex
}

type diskGeometry struct {
	Cylinders         int64
	MediaType         uint32
	TracksPerCylinder uint32
	SectorsPerTrack   uint32
	BytesPerSector    uint32
}

func OpenWindowsDisk(diskNumber uint32) (*WindowsDevice, error) {
	path := fmt.Sprintf(`\\.\PhysicalDrive%d`, diskNumber)

	handle, err := windows.CreateFile(
		windows.StringToUTF16Ptr(path),
		windows.GENERIC_READ|windows.GENERIC_WRITE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
		nil,
		windows.OPEN_EXISTING,
		windows.FILE_ATTRIBUTE_NORMAL,
		0,
	)
	if err != nil {
		return nil, fmt.Errorf("opening disk: %w", err)
	}

	file := os.NewFile(uintptr(handle), path)

	// Get logical sector size.
	var geometry diskGeometry
	var returned uint32

	err = windows.DeviceIoControl(
		handle,
		ioctlDiskGetDriveGeometry,
		nil,
		0,
		(*byte)(unsafe.Pointer(&geometry)),
		uint32(unsafe.Sizeof(geometry)),
		&returned,
		nil,
	)
	if err != nil {
		file.Close()
		return nil, fmt.Errorf("getting disk geometry: %w", err)
	}

	// Get total disk capacity.
	var diskLength int64

	err = windows.DeviceIoControl(
		handle,
		ioctlDiskGetLengthInfo,
		nil,
		0,
		(*byte)(unsafe.Pointer(&diskLength)),
		uint32(unsafe.Sizeof(diskLength)),
		&returned,
		nil,
	)
	if err != nil {
		file.Close()
		return nil, fmt.Errorf("getting disk length: %w", err)
	}

	sectorSize := geometry.BytesPerSector

	if sectorSize == 0 || diskLength <= 0 ||
		diskLength%int64(sectorSize) != 0 {
		file.Close()
		return nil, fmt.Errorf("invalid disk geometry")
	}

	return &WindowsDevice{
		file:       file,
		blockSize:  sectorSize,
		blockCount: uint64(diskLength) / uint64(sectorSize),
	}, nil
}

func (d *WindowsDevice) BlockSize() uint32 {
	return d.blockSize
}

func (d *WindowsDevice) BlockCount() uint64 {
	return d.blockCount
}

func (d *WindowsDevice) ReadBlocks(startBlock uint64, count uint32) ([]byte, error) {
	if count == 0 {
		return []byte{}, nil
	}

	if startBlock >= d.blockCount ||
		uint64(count) > d.blockCount-startBlock {
		return nil, fmt.Errorf("read outside disk bounds")
	}

	size := uint64(count) * uint64(d.blockSize)
	offset := startBlock * uint64(d.blockSize)

	if size > uint64(int(^uint(0)>>1)) {
		return nil, fmt.Errorf("read too large")
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	data := make([]byte, int(size))

	n, err := d.file.ReadAt(data, int64(offset))
	if err != nil {
		return nil, err
	}

	if n != len(data) {
		return nil, fmt.Errorf("short read: %d of %d bytes", n, len(data))
	}

	return data, nil
}

// Writes are deliberately disabled for now.
func (d *WindowsDevice) WriteBlocks(startBlock uint64, data []byte) error {

	if len(data) == 0 {
		return nil
	}

	blockSize := uint64(d.blockSize)

	// Data must contain complete logical blocks.
	if uint64(len(data))%blockSize != 0 {
		return fmt.Errorf(
			"data size %d is not a multiple of block size %d",
			len(data), blockSize,
		)
	}

	count := uint64(len(data)) / blockSize

	// Validate disk boundaries.
	if startBlock >= d.blockCount ||
		count > d.blockCount-startBlock {
		return fmt.Errorf("write outside disk bounds")
	}

	offset := startBlock * uint64(d.blockSize)
	d.mu.Lock()
	defer d.mu.Unlock()

	NoOfBytesWritten, err := d.file.WriteAt(data, int64(offset))
	if err != nil {
		return err
	}

	if len(data) != NoOfBytesWritten {
		return fmt.Errorf("Short write: %d of %d bytes written", NoOfBytesWritten, len(data))
	}
	return nil
}

func (d *WindowsDevice) Flush() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.file.Sync()
}

func (d *WindowsDevice) Close() error {
	return d.file.Close()
}
