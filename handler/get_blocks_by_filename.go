package handler

import (
	"DistributedLab3/client/workerhttp"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"os"
)

type GetBlocksByNameHandler struct {
	uploadService *workerhttp.WorkerClient
	otherServers  []string
}

func NewGetBlocksByNameHandler(
	uploadService *workerhttp.WorkerClient,
	otherServers []string,
) *GetBlocksByNameHandler {
	return &GetBlocksByNameHandler{
		uploadService: uploadService,
		otherServers:  otherServers,
	}
}

type GetBlocksRequest struct {
	Name       string `json:"name" query:"name"`
	BlockStart int    `json:"block_start" query:"block_start"`
	BlockEnd   int    `json:"block_end" query:"block_end"`
}

func (h GetBlocksByNameHandler) Handle(ctx *fiber.Ctx) error {
	var request GetBlocksRequest
	err := ctx.QueryParser(&request)
	if err != nil {
		fmt.Println(err)
		return ctx.JSON(map[string]string{"status": "error", "detail": "failed parse json"})
	}

	filePath := fmt.Sprintf("./jsonMetadataStorage/%s_metadata.json", request.Name)
	file, err := os.Open(filePath)
	if err != nil {
		return ctx.JSON(map[string]string{"status": "error", "detail": "file not found"})
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			panic(err)
		}
	}(file)

	metadata, err := ReadJSON(filePath)
	if err != nil {
		return ctx.JSON(map[string]string{"status": "error", "detail": "file not found or failed to read file"})
	}

	if request.BlockStart > request.BlockEnd ||
		request.BlockStart < 0 ||
		request.BlockEnd >= len(metadata.Blocks) {
		return ctx.Status(fiber.StatusRequestedRangeNotSatisfiable).JSON(fiber.Map{"status": "error", "detail": "requested block range not satisfiable"})
	}

	blocksExist1 := false
	blocksExist2 := false
	for k := range metadata.Blocks {
		if metadata.Blocks[k].ID == request.BlockStart {
			blocksExist1 = true
		}
		if metadata.Blocks[k].ID == request.BlockEnd {
			blocksExist2 = true
		}
	}
	if !blocksExist1 || !blocksExist2 {
		return ctx.Status(fiber.StatusRequestedRangeNotSatisfiable).JSON(fiber.Map{"status": "error", "detail": "requested block range not satisfiable"})
	}

	tempFilePath := fmt.Sprintf("./storage/%s_%d_%d.temp", metadata.Filename, request.BlockStart, request.BlockEnd)
	tempFile, err := os.Create(tempFilePath)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "detail": "failed to create temp file"})
	}
	defer func(tempFile *os.File) {
		err := tempFile.Close()
		if err != nil {
			panic(err)
		}
	}(tempFile)

	expectedSize := int64(0)
	for i := request.BlockStart; i <= request.BlockEnd; i++ {
		var block *BlockInfo
		for _, b := range metadata.Blocks {
			if b.ID == i {
				block = &b
				break
			}
		}

		if block == nil {
			return ctx.Status(fiber.StatusRequestedRangeNotSatisfiable).JSON(fiber.Map{"status": "error", "detail": fmt.Sprintf("block %d not found", i)})
		}

		blockData, err := h.uploadService.GetObject(
			ctx.UserContext(),
			fmt.Sprintf("%s/%s", block.StoragePath, "block"),
			metadata.Filename,
			fmt.Sprintf("%d", block.ID),
		)
		if err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "detail": fmt.Sprintf("failed to get block %d, %v", block.ID, err)})
		}

		_, err = tempFile.Write(blockData)
		if err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "detail": "failed to write block to temp file"})
		}

		expectedSize += int64(len(blockData))
	}

	tempFileInfo, err := tempFile.Stat()
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "detail": "failed to get temp file info"})
	}

	if tempFileInfo.Size() != expectedSize {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "detail": "file size does not match expected size"})
	}

	return ctx.SendFile(tempFilePath)
}
