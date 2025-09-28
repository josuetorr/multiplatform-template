package storage

type Storer interface {
	Put(path string, bytes []byte) error
	Get(path string) ([]byte, error)
}
