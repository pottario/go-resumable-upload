package storage

import (
	"sync"

	file "github.com/adhikag24/go-resumable-upload/file"
)

type Storage interface {
	Save(id string, file file.File) error
	Find(id string) (file.File, bool, error)
}

func NewStorage() Storage {
	return &Store{
		RWMutex: sync.RWMutex{},
		files:   make(map[string]file.File, 0),
	}
}

// In memory store.
type Store struct {
	sync.RWMutex
	files map[string]file.File
}

func (s *Store) Find(id string) (file.File, bool, error) {
	s.RLock()
	defer s.RUnlock()
	metadata, exists := s.files[id]
	return metadata, exists, nil
}

func (s *Store) Save(id string, metadata file.File) error {
	s.Lock()
	defer s.Unlock()
	s.files[id] = metadata
	return nil
}
