package handler

import (
	"DistributedLab3/client/workerhttp"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"io"
	"math/rand"
	"mime/multipart"
	"strings"
)

type UploadNameHandler struct {
	uploadService *workerhttp.WorkerClient
	otherServers  []string
}

func NewUploadNameHandler(
	uploadService *workerhttp.WorkerClient,
	otherServers []string,
) *UploadNameHandler {
	return &UploadNameHandler{
		uploadService: uploadService,
		otherServers:  otherServers,
	}
}

func (h UploadNameHandler) Handle(ctx *fiber.Ctx) error {
	file, err := ctx.FormFile("document")
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(map[string]string{"status": "error", "detail": "failed to get file"})
	}

	if strings.Contains(file.Filename, "+") {
		return ctx.Status(fiber.StatusBadRequest).JSON(map[string]string{"status": "error", "detail": "invalid characters in file name"})
	}

	fileMetadata, blocks, err := CreateBlocks(file)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(map[string]string{"status": "error", "detail": err.Error()})
	}

	metadataDir := "./jsonMetadataStorage"
	metadataFile := fmt.Sprintf("%s/%s_metadata.json", metadataDir, file.Filename)

	for i, block := range blocks {
		randomHost := h.otherServers[rand.Intn(len(h.otherServers))]
		err := h.uploadService.PutObject(ctx.UserContext(), randomHost+"/block", i, fileMetadata.Filename, block)
		if err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(map[string]string{"status": "error", "detail": fmt.Sprintf("failed to send block %d: %v", i, err)})
		}
		fileMetadata.Blocks[i].StoragePath = randomHost

		err = WriteJSON(metadataFile, fileMetadata)
		if err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(map[string]string{"status": "error", "detail": "failed to write metadata file"})
		}
	}

	return ctx.JSON(map[string]string{"status": "ok", "detail": "file successfully uploaded"})
}

func CreateBlocks(file *multipart.FileHeader) (FileMetadata, [][]byte, error) {
	src, err := file.Open()
	if err != nil {
		return FileMetadata{}, nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer func(src multipart.File) {
		err := src.Close()
		if err != nil {
			panic(err)
		}
	}(src)

	fileMetadata := FileMetadata{
		Filename: file.Filename,
		Filesize: file.Size,
		Blocks:   []BlockInfo{},
	}

	var blocks [][]byte
	blockIndex := 0
	buffer := make([]byte, BlockSize)
	for {
		n, err := src.Read(buffer)
		if err != nil && err != io.EOF {
			return FileMetadata{}, nil, fmt.Errorf("failed to read file: %w", err)
		}
		if n == 0 {
			break
		}

		block := make([]byte, n)
		copy(block, buffer[:n])
		blocks = append(blocks, block)

		blockInfo := BlockInfo{
			ID:          blockIndex,
			StoragePath: "",
		}
		fileMetadata.Blocks = append(fileMetadata.Blocks, blockInfo)
		blockIndex++
	}

	return fileMetadata, blocks, nil
}
