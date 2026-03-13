package transport

import (
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"go_src/internal/domain/entities"
)

func ParseAuthHeader(c echo.Context) (uuid.UUID, string) {
	id := c.Get("userID")
	role := c.Get("role")
	roleStr := role.(entities.UserRole)
	userID := uuid.MustParse(id.(string))

	return userID, string(roleStr)
}
