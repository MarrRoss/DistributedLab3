package handler

import (
	"DistributedLab3/client/workerhttp"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"io"
	"mime/multipart"
)

type ReplaceBlockHandler struct {
	uploadService *workerhttp.WorkerClient
	otherServers  []string
}

func NewReplaceBlockHandlerHandler(
	uploadService *workerhttp.WorkerClient,
	otherServers []string,
) *ReplaceBlockHandler {
	return &ReplaceBlockHandler{
		uploadService: uploadService,
		otherServers:  otherServers,
	}
}

type ReplaceBlockRequest struct {
	Name  string `json:"name" form:"name"`
	Block int    `json:"block" form:"block"`
}

func (h *ReplaceBlockHandler) Handle(ctx *fiber.Ctx) error {
	var request ReplaceBlockRequest
	err := ctx.BodyParser(&request)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(map[string]string{"status": "error", "detail": "failed parse json"})
	}
	file, err := ctx.FormFile("file")
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(map[string]string{"status": "error", "detail": "failed to get file"})
	}

	filePath := fmt.Sprintf("./jsonMetadataStorage/%s_metadata.json", request.Name)
	metadata, err := ReadJSON(filePath)
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(map[string]string{"status": "error", "detail": "metadata file not found or failed to read"})
	}

	var blockToUpdate *BlockInfo
	for _, block := range metadata.Blocks {
		if block.ID == request.Block {
			blockToUpdate = &block
			break
		}
	}

	if blockToUpdate == nil {
		return ctx.Status(fiber.StatusNotFound).JSON(map[string]string{"status": "error", "detail": "block not found in json metadata file"})
	}

	fileData, err := file.Open()
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(map[string]string{"status": "error", "detail": "failed to open uploaded file"})
	}
	defer func(fileData multipart.File) {
		err := fileData.Close()
		if err != nil {
			panic(err)
		}
	}(fileData)

	newBlockData, err := io.ReadAll(fileData)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(map[string]string{"status": "error", "detail": "failed to read uploaded file data"})
	}
	if len(newBlockData) > BlockSize {
		return ctx.Status(fiber.StatusBadRequest).JSON(map[string]string{"status": "error", "detail": fmt.Sprintf("block size exceeds maximum allowed size of %d bytes", BlockSize)})
	}

	err = h.uploadService.UpdateObject(ctx.UserContext(), blockToUpdate.StoragePath+"/block", blockToUpdate.ID, metadata.Filename, newBlockData)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(map[string]string{"status": "error", "detail": fmt.Sprintf("failed to update block on host %s, err: %v", blockToUpdate.StoragePath, err)})
	}

	return ctx.JSON(map[string]string{"status": "ok", "detail": "block successfully updated"})
}
