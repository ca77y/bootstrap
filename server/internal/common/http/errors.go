package http

import (
	"fmt"
	stdhttp "net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func ErrorHandler(c echo.Context, err error) error {
	code := stdhttp.StatusInternalServerError
	message := err.Error()

	if e, ok := err.(*echo.HTTPError); ok {
		code = e.Code
		message = fmt.Sprintf("%v", e.Message)
	}

	return c.JSON(code, ErrorResponse{Error: message})
}

func InternalServerError(c echo.Context, message ...string) error {
	if len(message) == 0 {
		return c.JSON(stdhttp.StatusInternalServerError, ErrorResponse{Error: "Internal server error"})
	}

	return c.JSON(stdhttp.StatusInternalServerError, ErrorResponse{Error: message[0]})
}

func InternalServerErrorWithMessage(c echo.Context, message string) error {
	return InternalServerError(c, message)
}

func BadRequest(c echo.Context, message string) error {
	return c.JSON(stdhttp.StatusBadRequest, ErrorResponse{Error: message})
}

func NotFound(c echo.Context, value any) error {
	message := "Not found"

	switch typed := value.(type) {
	case string:
		message = typed
	case uuid.UUID:
		message = fmt.Sprintf("Entity with id %s not found", typed)
	case fmt.Stringer:
		message = typed.String()
	case nil:
		message = "Not found"
	default:
		message = fmt.Sprintf("%v", typed)
	}

	return c.JSON(stdhttp.StatusNotFound, ErrorResponse{Error: message})
}

func Unauthorized(c echo.Context, message string) error {
	return c.JSON(stdhttp.StatusUnauthorized, ErrorResponse{Error: message})
}

func Forbidden(c echo.Context, message string) error {
	return c.JSON(stdhttp.StatusForbidden, ErrorResponse{Error: message})
}

func PaymentRequired(c echo.Context, message string) error {
	return c.JSON(stdhttp.StatusPaymentRequired, ErrorResponse{Error: message})
}
