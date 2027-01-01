package datamodels

import (
	"fmt"
	"time"
)

type FileMetadata struct {
	Name         string
	Path         string
	Size         uint64
	LastModified int64
	Created      int64
	Type         uint8
	Flags        uint8
	Mode         uint16
}

func (metadata *FileMetadata) Print() {
	var fileType string

	switch metadata.Type {
	case 2:
		fileType = "Directory"
	case 1:
		fileType = "File"
	default:
		fileType = "Unknown"
	}

	fmt.Printf("FileMetadata: {\n"+
		"  Name: %s\n"+
		"  Path: %s\n"+
		"  Size: %d bytes\n"+
		"  LastModified: %s\n"+
		"  Created: %s\n"+
		"  Type: %s\n"+
		"  Flags: %d\n"+
		"  Mode: %04o\n"+
		"}\n",
		metadata.Name,
		metadata.Path,
		metadata.Size,
		time.UnixMilli(metadata.LastModified).Format("2006-01-02 15:04:05"),
		time.UnixMilli(metadata.Created).Format("2006-01-02 15:04:05"),
		fileType,
		metadata.Flags,
		metadata.Mode,
	)
}
