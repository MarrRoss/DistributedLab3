package handler

import (
	"DistributedLab3/client/workerhttp"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"os"
)

type GetFileByNameHandler struct {
	uploadService *workerhttp.WorkerClient
	otherServers  []string
}

func NewGetFileByNameHandler(
	uploadService *workerhttp.WorkerClient,
	otherServers []string,
) *GetFileByNameHandler {
	return &GetFileByNameHandler{
		uploadService: uploadService,
		otherServers:  otherServers,
	}
}

type GetFileRequest struct {
	Name string `json:"name" query:"name"`
}

func (h *GetFileByNameHandler) Handle(ctx *fiber.Ctx) error {
	var request GetFileRequest
	err := ctx.QueryParser(&request)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(map[string]string{"status": "error", "detail": "failed parse json"})
	}

	filePath := fmt.Sprintf("./jsonMetadataStorage/%s_metadata.json", request.Name)

	metadata, err := ReadJSON(filePath)
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(map[string]string{"status": "error", "detail": "file not found or failed to read file"})
	}

	outputFilePath := fmt.Sprintf("./storage/%s", metadata.Filename)
	outputFile, err := os.Create(outputFilePath)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(map[string]string{"status": "error", "detail": "failed to create output file"})
	}
	defer func(outputFile *os.File) {
		err := outputFile.Close()
		if err != nil {
			panic(err)
		}
	}(outputFile)

	for _, block := range metadata.Blocks {
		blockData, err := h.uploadService.GetObject(ctx.UserContext(), block.StoragePath+"/block", metadata.Filename, fmt.Sprintf("%d", block.ID))
		if err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(map[string]string{"status": "error", "detail": fmt.Sprintf("failed to get block %d", block.ID)})
		}

		_, err = outputFile.Write(blockData)
		if err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(map[string]string{"status": "error", "detail": "failed to write block to output file"})
		}
	}

	outputFileInfo, err := outputFile.Stat()
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(map[string]string{"status": "error", "detail": "failed to get output file info"})
	}

	if outputFileInfo.Size() != metadata.Filesize {
		return ctx.Status(fiber.StatusInternalServerError).JSON(map[string]string{"status": "error", "detail": "file size does not match metadata"})
	}

	//defer func() {
	//	err := os.Remove(outputFilePath)
	//	if err != nil {
	//		fmt.Printf("failed to delete file: %s\n", err)
	//	}
	//}()

	return ctx.SendFile(outputFilePath)
}
