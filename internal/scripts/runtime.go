package scripts

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"io"
	"os"
	"path/filepath"
)

//go:embed python-3.14.10-embed-amd64.zip
var archive []byte

func interpreter(dir string) (string, error) {
	dest := filepath.Join(dir, "python-3.14.10")
	exe := filepath.Join(dest, "python.exe")
	if _, err := os.Stat(exe); err == nil {
		return exe, nil
	} else if !os.IsNotExist(err) {
		return "", err
	}
	r, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return "", err
	}
	tmp, err := os.MkdirTemp(dir, "python-setup-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	for _, f := range r.File {
		if err := extract(tmp, f); err != nil {
			return "", err
		}
	}
	if err = os.Rename(tmp, dest); err != nil {
		return "", err
	}
	return exe, nil
}

func extract(dir string, f *zip.File) error {
	if !filepath.IsLocal(f.Name) {
		return os.ErrInvalid
	}
	path := filepath.Join(dir, f.Name)
	if f.FileInfo().IsDir() {
		return os.MkdirAll(path, 0700)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	src, err := f.Open()
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := os.Create(path)
	if err != nil {
		return err
	}
	_, err = io.Copy(dst, src)
	closeErr := dst.Close()
	if err != nil {
		return err
	}
	return closeErr
}
