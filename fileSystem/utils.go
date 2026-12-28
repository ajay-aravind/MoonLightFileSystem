package fileSystem

import (
	"fmt"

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
