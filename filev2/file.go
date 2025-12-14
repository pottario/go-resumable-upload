package filev2

import "time"

type File struct {
	ID            string
	Name          string
	TotalSize     uint64
	UploadedSize  uint64
	ContentType   string
	Checksum      string
	ExpiresAt     time.Time
	Path          string
	IsDeferLength bool
}
