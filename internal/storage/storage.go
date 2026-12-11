// Package storage saves uploaded files.
package storage

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
)

// Storage lets the disk be replaced (for example by S3) without touching handlers.
type Storage interface {
	Save(r io.Reader) (key, hash string, err error)
	Open(key string) (io.ReadSeekCloser, error)
}

type Disk struct{ Dir string }

func (d Disk) Save(r io.Reader) (string, string, error) {
	key := rand.Text() + ".pdf"
	f, err := os.OpenFile(filepath.Join(d.Dir, key), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", "", err
	}
	h := sha256.New()
	_, err = io.Copy(io.MultiWriter(f, h), r)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(f.Name())
		return "", "", err
	}
	return key, hex.EncodeToString(h.Sum(nil)), nil
}

func (d Disk) Open(key string) (io.ReadSeekCloser, error) {
	return os.Open(filepath.Join(d.Dir, filepath.Base(key)))
}
