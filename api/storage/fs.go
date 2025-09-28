package storage

import (
	"io/fs"
	"os"
)

type Filesystem struct{}

func (_fs *Filesystem) Put(path string, bytes []byte) error {
	return os.WriteFile(path, bytes, fs.ModePerm)
}

func (_fs *Filesystem) Get(path string) ([]byte, error) {
	return os.ReadFile(path)
}
