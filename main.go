package main

import (
	"DistributedLab3/client/workerhttp"
	"DistributedLab3/handler"
	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New(fiber.Config{
		ReadBufferSize: 4096 * 10,
		BodyLimit:      50 * 1024 * 1024,
	})
	client, err := workerhttp.NewWorkerClient()
	if err != nil {
		panic(err)
	}
	getFileHandler := handler.NewGetFileByNameHandler(
		client,
		[]string{
			"http://127.0.0.1:3001",
			"http://127.0.0.1:3002",
			"http://127.0.0.1:3003",
		})

	getBlocksHandler := handler.NewGetBlocksByNameHandler(
		client,
		[]string{
			"http://127.0.0.1:3001",
			"http://127.0.0.1:3002",
			"http://127.0.0.1:3003",
		})

	getExistenceHandler := handler.NewGetFileExistenceHandler()

	uploadFileHandler := handler.NewUploadNameHandler(
		client, []string{
			"http://127.0.0.1:3001",
			"http://127.0.0.1:3002",
			"http://127.0.0.1:3003",
		},
	)

	replaceBlockHandler := handler.NewReplaceBlockHandlerHandler(
		client, []string{
			"http://127.0.0.1:3001",
			"http://127.0.0.1:3002",
			"http://127.0.0.1:3003",
		},
	)

	deleteFileHandler := handler.NewDeleteFileByNameHandler(
		client, []string{
			"http://127.0.0.1:3001",
			"http://127.0.0.1:3002",
			"http://127.0.0.1:3003",
		},
	)

	app.Get("/ping", handler.GetPing)
	app.Get("/file", getFileHandler.Handle)
	app.Get("/file_blocks", getBlocksHandler.Handle)
	app.Get("/file_exists", getExistenceHandler.Handle)
	app.Post("/file", uploadFileHandler.Handle)
	app.Patch("/replace_block", replaceBlockHandler.Handle)
	app.Delete("/file", deleteFileHandler.Handle)

	err = app.Listen(":3000")
	if err != nil {
		return
	}
}
