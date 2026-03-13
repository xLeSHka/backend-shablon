package user

import (
	"context"
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"

	"go_src/internal/domain/entities"
	"go_src/internal/infra/logger"
	"go_src/internal/infra/validate"
	"go_src/internal/transport/api/dto/mapper"
	"go_src/internal/transport/api/dto/request"
	"go_src/pkg/transport"
)

// @Summary	Получение пользователей
// @Tags			user
// @Accept			json
// @Produce		json
// @Router			/api/v1/users [get]
// @Security Bearer
// @Param       page            query     int     false  "Номер страницы" default(0)
// @Param       size            query     int     false  "Размер страницы" default(20)
// @Param       role            query     string     false  "роль (admin/experimenter/approver/viewer)"
// @Success		200		{object}	response.ListUserResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) getUsers(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	_ = transport.ParseAuthHeader(c)

	var data request.GetAllUsersRequest

	if err := c.Bind(&data); err != nil {
		log.Errorf("getUsers: bind data error: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, "getUsers: bind data error")
	}

	if err := h.validator.Struct(data); err != nil {
		newerr := validate.ParseValidationError(err)
		log.Errorf("getUsers: validate data error: %v", newerr)

		return echo.NewHTTPError(http.StatusUnprocessableEntity, newerr)
	}
	getAllUserCommand, err := data.ToGetAllUserQuery(c.Request().Context())
	if err != nil {
		return h.handleError(log, err)
	}
	commandResult, err := h.userService.GetAllUser(getAllUserCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusOK, mapper.ToUserListResponse(commandResult.Result, commandResult.Total))
}

// @Summary	Получение себя
// @Tags			user
// @Accept			json
// @Produce		json
// @Router			/api/v1/users/me [get]
// @Security Bearer
// @Success		200		{object}	response.UserResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) getUser(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	id := transport.ParseAuthHeader(c)
	data := request.SpecifiedRequest{
		ID: id.String(),
	}
	getUserCommand, err := data.ToGetUserByIDQuery(c.Request().Context())
	if err != nil {
		return h.handleError(log, err)
	}
	commandResult, err := h.userService.GetUserByID(getUserCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusOK, mapper.ToUserResponse(commandResult.Result))
}

// @Summary	Апдейт себя
// @Tags			user
// @Accept			json
// @Produce		json
// @Router			/api/v1/users/me [patch]
// @Security Bearer
// @Param			request	body		request.UpdateMeRequest	true	"body"
// @Success		200		{object}	response.UserResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure		409		{object}	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) updateUser(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}
	id := transport.ParseAuthHeader(c)

	var data request.UpdateMeRequest

	if err := c.Bind(&data); err != nil {
		log.Errorf("updateUser: bind data error: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, "updateUser: bind data error")
	}
	err := h.conform.Struct(context.Background(), &data)
	if err != nil {
		log.Errorf("updateUser: conform data error: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, "updateUser: conform data error")
	}
	if err := h.validator.Struct(data); err != nil {
		newerr := validate.ParseValidationError(err)
		log.Errorf("updateUser: validate data error: %v", newerr)

		return echo.NewHTTPError(http.StatusUnprocessableEntity, newerr)
	}
	updateUserCommand, err := data.ToUpdateUserCommand(id, c.Request().Context())
	if err != nil {
		return h.handleError(log, err)
	}
	commandResult, err := h.userService.UpdateUser(updateUserCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusOK, mapper.ToUserResponse(commandResult.Result))
}

func (h *Route) handleError(l *logger.Logger, err error) error {
	l.Errorf("Error: %v", err)
	switch {
	case errors.Is(err, entities.ErrNotFound):
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	case errors.Is(err, entities.ErrAlreadyExists):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	case errors.Is(err, entities.ErrInvalidValue) || errors.Is(err, entities.ErrInvalidInput):
		return echo.NewHTTPError(http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, entities.ErrUnauthorized):
		return echo.NewHTTPError(http.StatusUnauthorized, err.Error())
	case errors.Is(err, entities.ErrForbidden):
		return echo.NewHTTPError(http.StatusForbidden, err.Error())
	case errors.Is(err, entities.ErrLocked):
		return echo.NewHTTPError(http.StatusLocked, err.Error())
	default:
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}
}
