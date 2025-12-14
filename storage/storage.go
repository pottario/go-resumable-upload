package storage

import (
	file "github.com/adhikag24/go-resumable-upload/filev2"
)

type Storage interface {
	Save(f file.File) error
	Find(id string) (file.File, bool, error)
}
