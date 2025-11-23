package api

import (
	"fmt"
	"time"
)

type FileMetadata struct {
	ID             string    // UUID
	UserID         string    // Foreign Key
	FileName       string
	S3Key          string
	SizeBytes      int64
	ChecksumSHA256 string
	IsDeleted      bool
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

var Meta FileMetadata 

func main() {
	fmt.Printf("%+v\n", Meta) 
    
	Meta.FileName = "initial_file.txt"
	fmt.Printf("Assigned value: %+v\n", Meta)
}