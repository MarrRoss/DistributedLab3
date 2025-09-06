package handler

import (
	"github.com/gofiber/fiber/v2"
	"os"
	"path/filepath"
	"strings"
)

type GetFileExistence struct{}

func NewGetFileExistenceHandler() *GetFileExistence {
	return &GetFileExistence{}
}

type GetExistenceRequest struct {
	Name string `json:"name"`
}

func (h GetFileExistence) Handle(ctx *fiber.Ctx) error {
	var request GetFileRequest
	err := ctx.QueryParser(&request)
	if err != nil {
		return ctx.JSON(fiber.Map{"status": "error", "detail": "failed to parse query parameters"})
	}

	fileFound := false

	err = filepath.Walk("./jsonMetadataStorage", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && strings.Contains(info.Name(), request.Name) && strings.HasSuffix(info.Name(), "_metadata.json") {
			fileFound = true
			return filepath.SkipDir
		}

		return nil
	})

	if err != nil && err != filepath.SkipDir {
		return ctx.JSON(fiber.Map{"status": "error", "detail": "failed to walk ./jsonMetadataStorage"})
	}

	if fileFound {
		return ctx.JSON(fiber.Map{"status": "ok", "detail": "file with this name exists"})
	}

	return ctx.JSON(fiber.Map{"status": "ok", "detail": "file with this name doesn`t exist"})
}
