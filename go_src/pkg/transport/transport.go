package transport

import (
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func ParseAuthHeader(c echo.Context) uuid.UUID {
	id := c.Get("userID")
	userID := uuid.MustParse(id.(string))

	return userID
}
