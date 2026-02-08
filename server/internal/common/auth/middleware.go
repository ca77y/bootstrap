package auth

import (
	"fmt"
	"net/http"
	"strings"

	appauth "bootstrap/internal/app/auth"
	jhttp "bootstrap/internal/common/http"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

func ClerkAuthMiddleware(authService *appauth.Service) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if authService == nil {
				return jhttp.InternalServerError(c, "auth service is not initialized")
			}

			sessionToken := getSessionToken(c.Request())
			if sessionToken == "" {
				zap.S().Warn("missing session token on protected route request")
				return jhttp.Unauthorized(c, "missing session token")
			}

			currentUser, err := authService.GetOrCreateCurrentUser(c.Request().Context(), sessionToken)
			if err != nil {
				zap.S().Warnw("failed to resolve current user from session token", "error", err)
				return jhttp.Unauthorized(c, fmt.Sprintf("failed to get or create user: %v", err))
			}

			requestContext := ContextWithCurrentUser(c.Request().Context(), currentUser)
			c.SetRequest(c.Request().WithContext(requestContext))

			return next(c)
		}
	}
}

func getSessionToken(r *http.Request) string {
	authHeader := r.Header.Get("Authorization")
	if authHeader != "" {
		return strings.TrimPrefix(authHeader, "Bearer ")
	}

	cookie, err := r.Cookie("__session")
	if err != nil {
		return ""
	}

	return cookie.Value
}
