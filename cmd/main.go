package main

import (
	"file_reader_v1/internal/handler"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func main() {

	e := echo.New()

	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())
	e.Use(middleware.BodyLimit(2 * 1024 * 1024))

	// upload file endpoint
	e.POST("/upload", handler.UploadFile)

	e.Start(":8080")

}
