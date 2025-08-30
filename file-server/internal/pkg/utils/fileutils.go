package utils

import (
	"io"
)

type FileReader interface {
	io.ReaderAt
	io.Seeker
	io.Reader
}

func ReadFileRange(fileReader FileReader, startByte, endByte int64) ([]byte, error) {
	bytesToRead := endByte - startByte + 1
	buffer := make([]byte, bytesToRead)
	n, err := fileReader.ReadAt(buffer, startByte)
	if err != nil && err != io.EOF {
		return nil, err
	}
	return buffer[:n], err
}
