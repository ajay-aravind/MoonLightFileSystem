package fileSystem

import (
	"fmt"
	"math"
	"time"

	datamodels "github.com/ajay-aravind/MoonLightFileSystem/fileSystem/dataModels"
)

func Format(fs *FileSystem) error {

	fmt.Println("starting validating the disk")
	// 1. Validate device properties.
	err := validateDevice(fs)
	if err != nil {
		return err
	}

	fmt.Println("calculating superblock")
	// 2. Calculate filesystem layout.
	sb, err := calculateSuperBlock(fs)
	if err != nil {
		return err
	}

	fmt.Println("intializing block bitmap")
	// 3. Initialize block bitmap.
	if err := initializeBlockBitmap(sb, fs); err != nil {
		return err
	}

	fmt.Println("intializing inode bitmap")
	// 4. Initialize inode bitmap.
	if err := initializeInodeBitmap(sb, fs); err != nil {
		return err
	}

	fmt.Println("intializing inode table")
	// 5. Initialize inode table.
	if err := initializeInodeTable(sb, fs); err != nil {
		return err
	}

	fmt.Println("intializing root directory")
	// 6. Initialize root directory.
	if err := initializeRootDirectory(sb, fs); err != nil {
		return err
	}

	fmt.Println("validating super block")
	// 7. Validate superblock.
	if err := sb.Validate(fs); err != nil {
		return err
	}

	fmt.Println("writing backup super block")
	// 8. Write backup superblock.
	if err := sb.WriteBackup(fs); err != nil {
		return err
	}

	fmt.Println("writing primary super block")
	// 9. Write primary superblock.
	if err := sb.Write(fs, datamodels.SUPER_BLOCK_NUMBER); err != nil {
		return err
	}

	fmt.Println("flusing all writes")
	// 10. Flush all writes.
	if err := fs.Flush(); err != nil {
		return err
	}

	return nil
}

func initializeRootDirectory(sb *datamodels.SuperBlock, fs *FileSystem) error {
	//mark inode 0 occupied in inodebitmap
	inodeBitmapBlock, err := fs.ReadBlocks(sb.InodeBitmapStart, 1)
	if err != nil {
		return err
	}

	// set least significant bit as 1, marking 0th inode as filled
	inodeBitmapBlock[0] = inodeBitmapBlock[0] | 1
	err = fs.WriteBlocks(sb.InodeBitmapStart, inodeBitmapBlock)
	if err != nil {
		return err
	}

	//create inode for root directory in inode table
	rootInode := &datamodels.Inode{
		Type:           datamodels.INODE_TYPE_DIRECTORY,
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

	err = rootInode.Write(fs, sb, 0)
	if err != nil {
		return err
	}

	// create . and .. file entries in the datablock
	currentFolderEntry := &datamodels.FileEntry{
		InodeNumber:  0,
		FileNameSize: datamodels.CURRENT_FOLDER_NAME_SIZE,
		Filename:     []byte(datamodels.CURRENT_FOLDER_NAME),
	}

	parentFolderEntry := &datamodels.FileEntry{
		InodeNumber:  0,
		FileNameSize: datamodels.PARENT_FOLDER_NAME_SIZE,
		Filename:     []byte(datamodels.PARENT_FOLDER_NAME),
	}

	// block an empty data block in block bitmap
	allocatedBlockNumber, err := allocateAndGetEmptyDataBlock(fs, sb)
	if err != nil {
		fmt.Println("Unable to allocate block for root directory")
		return err
	}

	// write file entries to the datablock
	err = currentFolderEntry.Write(fs, sb, allocatedBlockNumber, 0)
	if err != nil {
		return err
	}
	err = parentFolderEntry.Write(fs, sb, allocatedBlockNumber, 1)
	if err != nil {
		return err
	}

	// update that datablock pointer in inode
	rootInode.DirectBlocks[0] = allocatedBlockNumber
	// update size in the inode
	rootInode.Size = 2

	err = rootInode.Write(fs, sb, 0)
	if err != nil {
		return err
	}

	return nil
}

func allocateAndGetEmptyDataBlock(fs *FileSystem, sb *datamodels.SuperBlock) (uint64, error) {

	bitmapEnd := sb.BlockBitmapStart + sb.BlockBitmapLength
	for blockIndex := sb.BlockBitmapStart; blockIndex < bitmapEnd; blockIndex++ {
		bitmapBytes, err := fs.ReadBlocks(blockIndex, 1)
		if err != nil {
			return 0, err
		}

		for bitmapBytesIndex := uint32(0); bitmapBytesIndex < sb.BlockSize; bitmapBytesIndex++ {
			for bitIndex := uint32(0); bitIndex < 8; bitIndex++ {
				if bitmapBytes[bitmapBytesIndex]&(1<<bitIndex) == 0 {
					// set the bit to true
					bitmapBytes[bitmapBytesIndex] = bitmapBytes[bitmapBytesIndex] | (1 << bitIndex)
					// write the bitmap back to disk
					err := fs.WriteBlocks(blockIndex, bitmapBytes)
					if err != nil {
						return 0, err
					}
					// return the bit index
					return uint64(bitIndex+(bitmapBytesIndex*uint32(8))) + ((blockIndex - sb.BlockBitmapStart) * uint64(sb.BlockSize) * 8), nil
				}
			}
		}
	}
	return 0, fmt.Errorf("No room to store the data, all the data blocks are occupied")
}

func initializeInodeTable(sb *datamodels.SuperBlock, fs *FileSystem) error {
	var blockBytes []byte
	blockBytes = make([]byte, uint64(sb.BlockSize))
	for i := sb.InodeTableStart; i < sb.InodeTableStart+sb.InodeTableLength; i++ {
		err := fs.WriteBlocks(i, blockBytes)
		if err != nil {
			return err
		}
	}
	return nil
}

func initializeInodeBitmap(sb *datamodels.SuperBlock, fs *FileSystem) error {
	var bitmapBytes []byte
	bitmapBytes = make([]byte, sb.InodeBitmapLength*uint64(sb.BlockSize))

	err := fs.WriteBlocks(sb.InodeBitmapStart, bitmapBytes)
	return err
}

func initializeBlockBitmap(sb *datamodels.SuperBlock, fs *FileSystem) error {

	var bitmapBytes []byte
	bitmapBytes = make([]byte, sb.BlockBitmapLength*uint64(sb.BlockSize))

	for i := datamodels.SUPER_BLOCK_NUMBER; i < datamodels.SUPER_BLOCK_NUMBER+uint64(datamodels.SUPER_BLOCK_LENGTH); i++ {
		byteIndex := i / 8
		bitIndex := i % 8
		bitmapBytes[byteIndex] = bitmapBytes[byteIndex] | (1 << bitIndex)
	}

	for i := sb.BlockBitmapStart; i < sb.BlockBitmapStart+sb.BlockBitmapLength; i++ {
		byteIndex := i / 8
		bitIndex := i % 8
		bitmapBytes[byteIndex] = bitmapBytes[byteIndex] | (1 << bitIndex)
	}

	for i := sb.InodeBitmapStart; i < sb.InodeBitmapStart+sb.InodeBitmapLength; i++ {
		byteIndex := i / 8
		bitIndex := i % 8
		bitmapBytes[byteIndex] = bitmapBytes[byteIndex] | (1 << bitIndex)
	}

	for i := sb.InodeTableStart; i < sb.InodeTableStart+sb.InodeTableLength; i++ {
		byteIndex := i / 8
		bitIndex := i % 8
		bitmapBytes[byteIndex] = bitmapBytes[byteIndex] | (1 << bitIndex)
	}

	for i := sb.TotalBlocks - datamodels.BACKUP_SUPER_BLOCK_LENGTH; i < sb.TotalBlocks; i++ {
		byteIndex := i / 8
		bitIndex := i % 8
		bitmapBytes[byteIndex] = bitmapBytes[byteIndex] | (1 << bitIndex)
	}

	err := fs.WriteBlocks(sb.BlockBitmapStart, bitmapBytes)
	return err
}

func calculateSuperBlock(fs *FileSystem) (*datamodels.SuperBlock, error) {

	var sb *datamodels.SuperBlock
	sb = &datamodels.SuperBlock{}

	sb.Version = 1
	sb.BlockSize = fs.BlockSize()
	sb.TotalBlocks = fs.BlockCount()
	sb.BlockBitmapStart = datamodels.SUPER_BLOCK_NUMBER + uint64(datamodels.SUPER_BLOCK_LENGTH)
	bitsPerBlock := uint64(sb.BlockSize) * 8
	sb.BlockBitmapLength = (sb.TotalBlocks + bitsPerBlock - 1) / bitsPerBlock // integer round up math, if the division has any reminder                       // should be 512

	sb.InodeBitmapStart = sb.BlockBitmapStart + sb.BlockBitmapLength
	inodeBitsPerBlock := uint64(sb.BlockSize) * 8
	sb.InodeBitmapLength = (uint64(datamodels.MAX_INODES_SUPPORTED) + inodeBitsPerBlock - 1) / inodeBitsPerBlock
	sb.InodeTableStart = sb.InodeBitmapStart + sb.InodeBitmapLength
	sb.InodeTableLength = (uint64(datamodels.MAX_INODES_SUPPORTED)*uint64(datamodels.EXPECTED_INODE_SIZE) +
		uint64(sb.BlockSize) - 1) / uint64(sb.BlockSize)

	sb.DataRegionStart = sb.InodeTableStart + sb.InodeTableLength // should be 545 + 32768 = 33313
	occupiedBlocksSoFar := (sb.DataRegionStart + datamodels.BACKUP_SUPER_BLOCK_LENGTH)

	if occupiedBlocksSoFar > sb.TotalBlocks {
		return nil, fmt.Errorf("device does not have enough space")
	}

	sb.DataRegionLength = sb.TotalBlocks - occupiedBlocksSoFar // 16,743,902

	sb.RootInodeNumber = uint64(datamodels.ROOT_INODE_NUMBER)
	sb.InodeSize = datamodels.EXPECTED_INODE_SIZE
	sb.TotalInodes = uint64(datamodels.MAX_INODES_SUPPORTED)
	sb.FreeBlocks = sb.TotalBlocks - occupiedBlocksSoFar

	// err := sb.Write(fs, datamodels.SUPER_BLOCK_NUMBER)
	return sb, nil
}

func validateDevice(fs *FileSystem) error {

	if fs == nil {
		return fmt.Errorf("filesystem is nil")
	}

	if fs.device == nil {
		return fmt.Errorf("device is nil")
	}

	deviceBlockSize := fs.device.BlockSize()
	deviceBlockCount := fs.device.BlockCount()

	if deviceBlockSize == 0 {
		return fmt.Errorf("device block size cannot be zero")
	}

	if deviceBlockCount == 0 {
		return fmt.Errorf("device block count cannot be zero")
	}

	if fs.blockSize == 0 {
		return fmt.Errorf("filesystem block size cannot be zero")
	}

	// Filesystem blocks must contain an integral number of device blocks.
	if fs.blockSize%deviceBlockSize != 0 {
		return fmt.Errorf(
			"filesystem block size (%d) must be divisible by device block size (%d)",
			fs.blockSize, deviceBlockSize,
		)
	}

	// Check for uint64 multiplication overflow.
	if deviceBlockCount > math.MaxUint64/uint64(deviceBlockSize) {
		return fmt.Errorf("device capacity overflows uint64")
	}

	deviceCapacity := deviceBlockCount * uint64(deviceBlockSize)

	// Filesystem capacity must contain complete filesystem blocks.
	if deviceCapacity%uint64(fs.blockSize) != 0 {
		return fmt.Errorf(
			"device capacity (%d bytes) is not aligned to filesystem block size (%d)",
			deviceCapacity, fs.blockSize,
		)
	}

	fsBlockCount := deviceCapacity / uint64(fs.blockSize)

	// Need at least a superblock and one additional block.
	if fsBlockCount <= uint64(datamodels.SUPER_BLOCK_LENGTH) {
		return fmt.Errorf("device does not have enough space")
	}

	return nil
}
