package fileSystem

import (
	"time"

	datamodels "github.com/ajay-aravind/MoonLightFileSystem/fileSystem/dataModels"
)

func Format(fs *FileSystem) error {

	// // 1. Validate device properties.

	// 2. Calculate filesystem layout.
	sb, err := calculateSuperBlock(fs)
	if err != nil {
		return err
	}

	// 3. Initialize block bitmap.
	if err := initializeBlockBitmap(sb, fs); err != nil {
		return err
	}

	// 4. Initialize inode bitmap.
	if err := initializeInodeBitmap(sb, fs); err != nil {
		return err
	}

	// 5. Initialize inode table.
	if err := initializeInodeTable(sb, fs); err != nil {
		return err
	}

	// 6. Initialize root directory.
	if err := initializeRootDirectory(sb, fs); err != nil {
		return err
	}

	// // 7. Validate superblock.
	// if err := sb.validate(fs.fsBlock); err != nil {
	// 	return err
	// }

	// // 8. Write backup superblock.
	// if err := sb.writeBackup(fs.fsBlock); err != nil {
	// 	return err
	// }

	// // 9. Write primary superblock.
	// if err := sb.write(fs.fsBlock); err != nil {
	// 	return err
	// }

	// // 10. Flush all writes.
	// if err := fs.fsBlock.Flush(); err != nil {
	// 	return err
	// }

	return nil
}

func initializeRootDirectory(sb *datamodels.SuperBlock, fs *FileSystem) error {
	//mark inode 0 occupied in inodebitmap
	bitmapBlock, err := fs.ReadBlocks(sb.InodeBitmapStart, 1)
	if err != nil {
		return err
	}

	// set least significant bit as 1, marking 0th inode as filled
	bitmapBlock[0] = bitmapBlock[0] | 1
	err = fs.WriteBlocks(sb.InodeBitmapStart, bitmapBlock)
	if err != nil {
		return err
	}
	var directPointers []uint64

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
		DirectBlocks:   [6]uint64(directPointers),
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
		FilenameSize: datamodels.CURRENT_FOLDER_NAME_SIZE,
		Filename:     []byte(datamodels.CURRENT_FOLDER_NAME),
	}

	parentFolderEntry := &datamodels.FileEntry{
		InodeNumber:  0,
		FilenameSize: datamodels.PARENT_FOLDER_NAME_SIZE,
		Filename:     []byte(datamodels.PARENT_FOLDER_NAME),
	}
	
	// block an empty data block in block bitmap
	// write file entries to the datablock
		//if size is zero, write at 0th index
		//if size is n, read n entries and check if there is enough space in the block
			// if there is enough space add entry and write block
			// else
				// check if there is sapce to write a deleted entry
					//write a deleted entry
				// else
					//leave it alone, while traversing we should truncate such a tail where data at the end is less than minimum file entry i.e 10 bytes
	// update that datablock pointer in inode
	// update size in the inode

	return nil
}

func blockAndGetEmptyDataBlock(fs *FileSystem, sb *datamodels.SuperBlock) error{
	
	for i := sb.BlockBitmapStart; i < sb.BlockBitmapLength; i++ {
		bitmapBytes, err := fs.ReadBlocks(i, 1)
		if err != nil{
			return err
		}
		for bitmapBytesIndex := 0; bitmapBytesIndex < sb.BlockSize(); bitmapBytesIndex++ {
			
		}	
	8
}

func initializeInodeTable(sb *datamodels.SuperBlock, fs *FileSystem) error {
	var blockBytes []byte
	blockBytes = make([]byte, uint64(sb.BlockSize))
	for i := sb.InodeTableStart; i < sb.InodeTableLength; i++ {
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

	for i := sb.BlockBitmapStart; i < sb.BlockBitmapLength; i++ {
		byteIndex := i / 8
		bitIndex := i % 8
		bitmapBytes[byteIndex] = bitmapBytes[byteIndex] | (1 << bitIndex)
	}

	for i := sb.InodeBitmapStart; i < sb.InodeBitmapLength; i++ {
		byteIndex := i / 8
		bitIndex := i % 8
		bitmapBytes[byteIndex] = bitmapBytes[byteIndex] | (1 << bitIndex)
	}

	for i := sb.InodeTableStart; i < sb.InodeTableLength; i++ {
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
	sb.BlockBitmapStart = datamodels.SUPER_BLOCK_NUMBER + uint64(datamodels.SUPER_BLOCK_LENGTH) //1
	sb.BlockBitmapLength = sb.TotalBlocks / (uint64(sb.BlockSize) * 8)                          // should be 512

	sb.InodeBitmapStart = sb.BlockBitmapStart + sb.BlockBitmapLength                                                                  // should be 513
	sb.InodeBitmapLength = uint64(datamodels.MAX_INODES_SUPPORTED / (sb.BlockSize * 8))                                               // should be 32
	sb.InodeTableStart = sb.InodeBitmapStart + sb.InodeBitmapLength                                                                   // should be 545
	sb.InodeTableLength = (uint64(datamodels.MAX_INODES_SUPPORTED) * uint64(datamodels.EXPECTED_INODE_SIZE)) / (uint64(sb.BlockSize)) //32768

	sb.DataRegionStart = sb.InodeTableStart + sb.InodeTableLength // should be 545 + 32768 = 33313
	occupiedBlocksSoFar := (sb.DataRegionStart + datamodels.BACKUP_SUPER_BLOCK_LENGTH)
	sb.DataRegionLength = sb.TotalBlocks - occupiedBlocksSoFar // 16,743,902

	sb.RootInodeNumber = uint64(datamodels.ROOT_INODE_NUMBER)
	sb.InodeSize = datamodels.EXPECTED_INODE_SIZE
	sb.TotalInodes = uint64(datamodels.MAX_INODES_SUPPORTED)
	sb.FreeBlocks = sb.TotalBlocks - occupiedBlocksSoFar

	err := sb.Write(fs)
	return sb, err
}
