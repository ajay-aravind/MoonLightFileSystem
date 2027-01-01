package fileSystem

import (
	"fmt"
	"strings"

	datamodels "github.com/ajay-aravind/MoonLightFileSystem/fileSystem/dataModels"
	"github.com/ajay-aravind/MoonLightFileSystem/fileSystem/fileSystemInterface"
)

func PrintBitmap(bitmapBytes []byte, start int) {
	fmt.Printf("Bitmap(%d) (Binary):\n", int(start))

	for i, b := range bitmapBytes {
		if int(b) > 0 {
			fmt.Printf("Byte %d: %08b\n", start+i, b)
		}
	}
}

func PrintBlockBitmap(fs fileSystemInterface.IfileSystem, sp *datamodels.SuperBlock) error {
	bitmapBytes, err := fs.ReadBlocks(sp.BlockBitmapStart, uint32(sp.BlockBitmapLength))
	if err != nil {
		return err
	}

	for blockIndex := 0; blockIndex < int(sp.BlockBitmapLength); blockIndex++ {
		blockStart := uint32(blockIndex) * sp.BlockSize
		blockEnd := uint32(blockStart) + sp.BlockSize

		PrintBitmap(bitmapBytes[blockStart:blockEnd], blockIndex)
	}
	return nil
}

func PrintInodeBitmap(fs fileSystemInterface.IfileSystem, sp *datamodels.SuperBlock) error {
	bitmapBytes, err := fs.ReadBlocks(sp.InodeBitmapStart, uint32(sp.InodeBitmapLength))
	if err != nil {
		return err
	}
	for blockIndex := 0; blockIndex < int(sp.InodeBitmapLength); blockIndex++ {
		blockStart := uint32(blockIndex) * sp.BlockSize
		blockEnd := uint32(blockStart) + sp.BlockSize

		PrintBitmap(bitmapBytes[blockStart:blockEnd], blockIndex)
	}
	return nil
}

func allocateAndGetEmptyDataBlock(fs fileSystemInterface.IfileSystem, sb *datamodels.SuperBlock) (uint64, error) {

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

func allocateAndGetInodeNumber(fs fileSystemInterface.IfileSystem, sb *datamodels.SuperBlock) (uint64, error) {

	bitmapEnd := sb.InodeBitmapStart + sb.InodeBitmapLength
	for blockIndex := sb.InodeBitmapStart; blockIndex < bitmapEnd; blockIndex++ {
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
					return uint64(bitIndex+(bitmapBytesIndex*uint32(8))) + ((blockIndex - sb.InodeBitmapStart) * uint64(sb.BlockSize) * 8), nil
				}
			}
		}
	}
	return 0, fmt.Errorf("No room to store the data, all the data blocks are occupied")
}

func GetInodeForPath(fs fileSystemInterface.IfileSystem, sb *datamodels.SuperBlock, path string) (uint32, error) {

	filePathTokens := strings.Split(path, "\\")
	// "\\test\\file.txt"

	directory := &Directory{
		Fs: fs,
		Sb: sb,
	}
	pathInode := &datamodels.Inode{}
	pathInodeNo := uint32(0)

	for index, pathToken := range filePathTokens {

		if pathToken == "" {
			continue
		}
		pathInode.Read(fs, sb, uint32(pathInodeNo))
		if pathInode.Type == datamodels.INODE_TYPE_FILE && len(filePathTokens) == index+1 {
			return pathInodeNo, nil
		} else if pathInode.Type == datamodels.INODE_TYPE_FILE && len(filePathTokens) != index+1 {
			return 0, fmt.Errorf("Unable to resolve the path. Token:%s is a file", pathToken)
		}

		fileEntries, err := directory.getFileEntryList(pathInode)
		if err != nil {
			return 0, err
		}

		foundChildPathToken := false
		for _, entry := range fileEntries {
			if string(entry.Filename) == pathToken {
				pathInodeNo = uint32(entry.InodeNumber)
				foundChildPathToken = true
				break
			}
		}
		if !foundChildPathToken {
			return 0, fmt.Errorf("Unable to resolve the path. Token:%s Not found", pathToken)
		}
	}
	return pathInodeNo, nil
}
