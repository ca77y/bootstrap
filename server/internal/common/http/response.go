package http

import (
	stdhttp "net/http"

	"github.com/labstack/echo/v4"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

type BodyData[T any] struct {
	Data T `json:"data"`
}

func OkResponse(c echo.Context) error {
	return c.JSON(stdhttp.StatusOK, map[string]bool{"ok": true})
}

func DataResponse[T any](c echo.Context, data T) error {
	return c.JSON(stdhttp.StatusOK, BodyData[T]{Data: data})
}

func CreatedResponse(c echo.Context, data any) error {
	return c.JSON(stdhttp.StatusCreated, data)
}
