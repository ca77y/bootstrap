package api

import (
	"bootstrap/ent"
	"bootstrap/internal/api/user"
	appauth "bootstrap/internal/app/auth"
	appuser "bootstrap/internal/app/user"
	"bootstrap/internal/common/auth"
	"bootstrap/internal/common/http"
	"bootstrap/internal/common/llmruntime"

	"github.com/labstack/echo/v4"
)

func RegisterRoutes(app *echo.Echo, databaseClient *ent.Client, llmRuntime *llmruntime.Runtime) {
	app.GET("/health", health)

	userRepository := appuser.NewEntRepository(databaseClient)
	userService := appuser.NewService(userRepository, llmRuntime)
	authService := appauth.NewService(userService)

	apiRouter := app.Group("/api/v1")

	protectedRouter := apiRouter.Group("", auth.ClerkAuthMiddleware(authService))
	user.ProtectedRoutes(protectedRouter.Group("/users"), userService)
}

func health(c echo.Context) error {
	return http.OkResponse(c)
}
