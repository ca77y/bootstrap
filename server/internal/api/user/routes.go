package user

import (
	"context"

	"bootstrap/ent"
	"bootstrap/internal/common/auth"
	"bootstrap/internal/common/http"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type service interface {
	Poem(ctx context.Context, currentUser *ent.UserEntity) (string, error)
}

type handler struct {
	service service
}

func ProtectedRoutes(group *echo.Group, userService service) {
	h := handler{service: userService}
	group.GET("/me", me)
	group.POST("/me/poem", h.poem)
}

func me(c echo.Context) error {
	currentUser := auth.CurrentUserFromContext(c.Request().Context())
	if currentUser == nil {
		zap.S().Warn("current user is missing in request context for /users/me")
		return http.Unauthorized(c, "current user is missing")
	}

	return http.DataResponse(c, GetMeResponse{
		ID:        currentUser.ID.String(),
		Email:     currentUser.Email,
		FirstName: currentUser.FirstName,
		LastName:  currentUser.LastName,
		CreatedAt: currentUser.CreatedAt,
	})
}

func (h handler) poem(c echo.Context) error {
	currentUser := auth.CurrentUserFromContext(c.Request().Context())
	if currentUser == nil {
		zap.S().Warn("current user is missing in request context for /users/me/poem")
		return http.Unauthorized(c, "current user is missing")
	}

	poem, err := h.service.Poem(c.Request().Context(), currentUser)
	if err != nil {
		zap.S().Errorw(
			"failed to generate user poem",
			"userID",
			currentUser.ID.String(),
			"error",
			err,
		)
		return http.InternalServerError(c, "failed to generate poem")
	}

	return http.DataResponse(c, GetPoemResponse{Poem: poem})
}
