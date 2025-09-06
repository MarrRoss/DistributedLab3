package handler

import (
	"DistributedLab3/client/workerhttp"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"os"
	"path/filepath"
	"strings"
)

type DeleteFileByNameHandler struct {
	uploadService *workerhttp.WorkerClient
	otherServers  []string
}

func NewDeleteFileByNameHandler(
	uploadService *workerhttp.WorkerClient,
	otherServers []string,
) *DeleteFileByNameHandler {
	return &DeleteFileByNameHandler{
		uploadService: uploadService,
		otherServers:  otherServers,
	}
}

type DeleteFileRequest struct {
	Name string `json:"name" query:"name"`
}

func (h DeleteFileByNameHandler) Handle(ctx *fiber.Ctx) error {
	var request GetFileRequest
	err := ctx.QueryParser(&request)
	if err != nil {
		return ctx.JSON(map[string]string{"status": "error", "detail": "failed parse json"})
	}

	filePath := fmt.Sprintf("./jsonMetadataStorage/%s_metadata.json", request.Name)

	for _, v := range h.otherServers {
		err := h.uploadService.DeleteObject(ctx.UserContext(), v+"/block", request.Name)
		if err != nil {
			return ctx.JSON(map[string]string{"status": "error", "detail": fmt.Sprintf("failed to delete file part on %v, err: %v", v, err)})
		}
	}

	if err := os.Remove(filePath); err != nil {
		return ctx.Status(fiber.StatusInternalServerError).
			JSON(fiber.Map{
				"status": "error",
				"detail": fmt.Sprintf("failed to delete json file: %v", err),
			})
	}

	err = ClearStorage(ctx, "./storage", request.Name)
	if err != nil {
		err := ctx.JSON(map[string]string{"status": "ok", "detail": "failed to delete files from storage"})
		if err != nil {
			return err
		}
	}

	return ctx.JSON(map[string]string{"status": "ok", "detail": "file successfully deleted"})
}

func ClearStorage(ctx *fiber.Ctx, storageDir string, name string) error {
	err := filepath.Walk(storageDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.Contains(info.Name(), name) {
			if err := os.Remove(path); err != nil {
				return fmt.Errorf("failed to delete file %s: %w", path, err)
			}
		}
		return nil
	})
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).
			JSON(fiber.Map{
				"status": "error",
				"detail": fmt.Sprintf("failed to delete files from storage: %v", err),
			})
	}
	return err
}
