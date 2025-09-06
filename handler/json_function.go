package handler

import (
	"encoding/json"
	"io"
	"os"
)

const BlockSize = 4096

type BlockInfo struct {
	ID          int    `json:"id"`
	StoragePath string `json:"storage_path"`
}

type FileMetadata struct {
	Filename string      `json:"filename"`
	Filesize int64       `json:"filesize"`
	Blocks   []BlockInfo `json:"blocks"`
}

func ReadJSON(filename string) (FileMetadata, error) {
	var metadata FileMetadata

	file, err := os.Open(filename)
	if err != nil {
		return metadata, err
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			panic(err)
		}
	}(file)

	bytes, err := io.ReadAll(file)
	if err != nil {
		return metadata, err
	}

	if len(bytes) == 0 {
		return metadata, nil
	}

	if err := json.Unmarshal(bytes, &metadata); err != nil {
		return metadata, err
	}
	return metadata, nil
}

func WriteJSON(filename string, metadata FileMetadata) error {
	bytes, err := json.Marshal(metadata)
	if err != nil {
		panic(err)
	}

	return os.WriteFile(filename, bytes, 0644)
}
