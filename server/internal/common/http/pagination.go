package http

import (
	stdhttp "net/http"

	"github.com/labstack/echo/v4"
)

type PaginationParams struct {
	Page     int `query:"page"`
	PageSize int `query:"page_size"`
}

type PaginatedParamsResponseData struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
	Total    int `json:"total"`
}

type PaginatedResponseData[T any] struct {
	Data       T                           `json:"data"`
	Pagination PaginatedParamsResponseData `json:"pagination"`
}

func parsePaginationParams(c echo.Context) (*PaginationParams, error) {
	params := &PaginationParams{}
	if err := c.Bind(params); err != nil {
		return nil, err
	}

	if params.PageSize == 0 {
		params.PageSize = 10
	}

	return params, nil
}

func Pagination(c echo.Context) (*PaginationParams, error) {
	params, err := parsePaginationParams(c)
	if err != nil {
		return nil, err
	}

	if params.Page < 0 {
		return nil, BadRequest(c, "page must be greater than 0")
	}

	if params.PageSize < 0 || params.PageSize > 100 {
		return nil, BadRequest(c, "page_size must be between 0 and 100")
	}

	return params, nil
}

func PaginatedResponse[T any](c echo.Context, data T, total int) error {
	params, err := parsePaginationParams(c)
	if err != nil {
		return err
	}

	return c.JSON(stdhttp.StatusOK, PaginatedResponseData[T]{
		Data: data,
		Pagination: PaginatedParamsResponseData{
			Page:     params.Page,
			PageSize: params.PageSize,
			Total:    total,
		},
	})
}
