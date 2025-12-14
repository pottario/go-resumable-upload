package hash

import (
	"crypto/md5"
	"fmt"
	"io"
)

// MD5 algorithm.
func GetHashValFromFile(file io.ReadCloser) (string, error) {
	hash := md5.New()

	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	hashVal := fmt.Sprintf("%x", hash.Sum(nil))

	return hashVal, nil
}
