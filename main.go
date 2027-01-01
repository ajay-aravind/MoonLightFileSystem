package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"log"

	"github.com/ajay-aravind/MoonLightFileSystem/fileSystem"
	"github.com/ajay-aravind/MoonLightFileSystem/fileSystem/blockdevice"
	datamodels "github.com/ajay-aravind/MoonLightFileSystem/fileSystem/dataModels"
)

const (
	TEST_DISK_NUMBER = 2
)

func main() {
	// FormatTest()
	// ReadFileSystemLayout()
	// fileCrudTest()
	// PrintFileEntries()
	WriteAndReadFromFile()
	// PathResolutionTest("\\life.go")
	// PathResolutionTest("\\test.txt")
	// PathResolutionTest("\\test2.txt")
	// PathResolutionTest("\\impDoc.doc")
}

func PathResolutionTest(fileName string) {
	fs, sp := initDisk()

	inodeNo, err := fileSystem.GetInodeForPath(fs, sp, fileName)

	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Inode no: ", inodeNo)
}

func initDisk() (*fileSystem.FileSystem, *datamodels.SuperBlock) {

	fs, err := fileSystem.InitializeFileSystemBlock()
	if err != nil {
		log.Fatal(err)
	}

	sp := &datamodels.SuperBlock{}
	err = sp.Read(fs)
	if err != nil {
		log.Fatal(err)
	}
	return fs, sp
}

func WriteAndReadFromFile() {
	disk, err := blockdevice.OpenWindowsDisk(TEST_DISK_NUMBER)
	if err != nil {
		log.Fatal(err)
	}
	defer disk.Close()

	fs, err := fileSystem.InitializeFileSystemBlock()
	if err != nil {
		log.Fatal(err)
	}

	sp := &datamodels.SuperBlock{}
	err = sp.Read(fs)
	if err != nil {
		log.Fatal(err)
	}
	handler, err := fileSystem.OpenFile("testdup.txt", 0)
	if err != nil {
		log.Fatal(err)
	}

	targetText := []byte("This is my file system!")

	n, err := handler.Write(targetText)
	fmt.Println("Wrote ", n, "bytes")
	if err != nil {
		log.Fatal(err)
	}

	textFromDisk := make([]byte, len(targetText))
	n, err = handler.Read(textFromDisk)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Text read from disk: " + string(textFromDisk))
}

func PrintFileEntries() {
	disk, err := blockdevice.OpenWindowsDisk(TEST_DISK_NUMBER)
	if err != nil {
		log.Fatal(err)
	}
	defer disk.Close()

	fs, err := fileSystem.InitializeFileSystemBlock()
	if err != nil {
		log.Fatal(err)
	}

	byteBlocks, _ := fs.ReadBlocks(33313, 1)
	j := 0

	for i := 0; i < 5; i++ {

		fileSize := binary.LittleEndian.Uint16(byteBlocks[j+8 : j+10])
		fmt.Printf("%d\n", binary.LittleEndian.Uint64(byteBlocks[j:j+8]))
		fmt.Printf("%d\n", fileSize)
		fmt.Printf("%s\n", string(byteBlocks[j+10:j+10+int(fileSize)]))
		j += 10 + int(fileSize)
	}
}

func fileCrudTest() {
	disk, err := blockdevice.OpenWindowsDisk(TEST_DISK_NUMBER)
	if err != nil {
		log.Fatal(err)
	}
	defer disk.Close()

	fs, err := fileSystem.InitializeFileSystemBlock()
	if err != nil {
		log.Fatal(err)
	}

	sp := &datamodels.SuperBlock{}
	err = sp.Read(fs)
	if err != nil {
		log.Fatal(err)
	}

	dr := &fileSystem.Directory{
		Fs: fs,
		Sb: sp,
	}

	// dr.CreateFile("detach.doc", datamodels.INODE_TYPE_FILE)
	files, err := dr.ListDirectoryFiles("/")
	for _, file := range files {
		file.Print()
	}
	_, err = dr.CreateFile("testdup.txt", datamodels.INODE_TYPE_FILE)

	if err != nil {
		log.Fatal(err)
	}

	_, err = dr.CreateFile("test2.txt", datamodels.INODE_TYPE_FILE)

	if err != nil {
		log.Fatal(err)
	}

	_, err = dr.CreateFile("impDoc.doc", datamodels.INODE_TYPE_FILE)

	if err != nil {
		log.Fatal(err)
	}

	files, err = dr.ListDirectoryFiles("/")
	for _, file := range files {
		file.Print()
	}
}

func FormatTest() {
	disk, err := blockdevice.OpenWindowsDisk(TEST_DISK_NUMBER)
	if err != nil {
		log.Fatal(err)
	}
	defer disk.Close()
	fs, err := fileSystem.InitializeFileSystemBlock()
	if err != nil {
		log.Fatal(err)
	}

	err = fileSystem.Format(fs)
	if err != nil {
		log.Fatal(err)
	}

	sp := &datamodels.SuperBlock{}
	err = sp.Read(fs)
	if err != nil {
		log.Fatal(err)
	} else {
		sp.Print()
	}
}

// disk should already be formatted
func ReadFileSystemLayout() {
	disk, err := blockdevice.OpenWindowsDisk(TEST_DISK_NUMBER)
	if err != nil {
		log.Fatal(err)
	}
	defer disk.Close()

	fs, err := fileSystem.InitializeFileSystemBlock()
	if err != nil {
		log.Fatal(err)
	}

	sp := &datamodels.SuperBlock{}
	err = sp.Read(fs)
	if err != nil {
		log.Fatal(err)
	} else {
		sp.Print()
	}

	// fileSystem.PrintInodeBitmap(fs, sp)
	// fileSystem.PrintBlockBitmap(fs, sp)
	in := &datamodels.Inode{}
	in.Read(fs, sp, 0)
	in.Print()

	fe := &datamodels.FileEntry{}
	err = fe.Read(fs, 33313, []byte("."))

	if err != nil {
		log.Fatal(err)
	}
	fe.Print()

	err = fe.Read(fs, 33313, []byte(".."))

	if err != nil {
		log.Fatal(err)
	}
	fe.Print()
}

func WriteTestDisk() {
	disk, err := blockdevice.OpenWindowsDisk(2)
	if err != nil {
		log.Fatal(err)
	}
	defer disk.Close()

	fmt.Printf("Logical sector size: %d\n", disk.BlockSize())
	fmt.Printf("Total sectors: %d\n", disk.BlockCount())

	// We'll use sector 100, leaving sector 0 untouched.
	testSector := uint64(100)

	// Prepare a test pattern.
	writeData := make([]byte, disk.BlockSize())

	copy(writeData, []byte("MINIFS_WRITE_TEST"))

	// Write to disk.
	err = disk.WriteBlocks(testSector, writeData)
	if err != nil {
		log.Fatal("Write failed: ", err)
	}

	// Flush the write.
	if err := disk.Flush(); err != nil {
		log.Fatal("Flush failed: ", err)
	}

	fmt.Println("Write successful")

	// Read the same sector.
	readData, err := disk.ReadBlocks(testSector, 1)
	if err != nil {
		log.Fatal("Read failed: ", err)
	}

	// Compare the contents.
	if !bytes.Equal(writeData, readData) {
		log.Fatal("Verification failed: data mismatch")
	}

	fmt.Println("Read successful")
	fmt.Println("Data verification successful")
	fmt.Printf("% x\n", readData)
}

func DiskReadTest() {
	// We have verified that PhysicalDrive2 is our experimental disk.
	disk, err := blockdevice.OpenWindowsDisk(2)
	if err != nil {
		log.Fatal(err)
	}
	defer disk.Close()

	fmt.Println("Disk opened successfully")
	fmt.Printf("Logical sector size: %d bytes\n", disk.BlockSize())
	fmt.Printf("Total sectors: %d\n", disk.BlockCount())
	fmt.Printf("Disk capacity: %.2f GiB\n",
		float64(disk.BlockSize())*float64(disk.BlockCount())/(1024*1024*1024))

	// Read the first logical sector.
	data, err := disk.ReadBlocks(3, 2)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("\nSector 0 contents (%d bytes):\n", len(data))
	fmt.Printf("% x\n", data)
}
