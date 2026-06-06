package main

import (
	"os"
	"path/filepath"
)


// Your function
func SaveData1(path string, data []byte) error {
	fp, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0664)
	if err != nil {
		return err
	}
	defer fp.Close()
	_, err = fp.Write(data)
	if err != nil {
		return err
	}
	return fp.Sync() // Ensure data is written to disk
}

// Your function
func SaveData2(path string, data []byte) error {
	tmp := path + ".tmp"

	fp, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0664)
	if err != nil {
		return err
	}

	defer func() {
		fp.Close()
		if err != nil {
			os.Remove(tmp) // Clean up the temporary file on error
		}
	}()

	if _,err = fp.Write(data); err != nil {
		return err
	}

	if err = fp.Sync(); err != nil {
		return err
	}

	dir := filepath.Dir(path)
	pdf, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer pdf.Close()

	err = os.Rename(tmp, path) // Atomically replace the original file
	if err != nil {
		return err
	}
	
	return pdf.Sync() // Ensure the directory entry is updated on disk
}