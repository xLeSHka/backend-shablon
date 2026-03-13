package auth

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
)

// @Summary	Создание пользователя
// @Tags			user
// @Accept			json
// @Produce		json
// @Router			/api/v1/auth [post]
// @Security Bearer
// @Param			request	body		request.RegisterRequest	true	"body"
// @Success		201		{object}	response.TokenResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure 	403 	{object} 	entities.DomainError
// @Failure 	404 	{object} 	entities.DomainError
// @Failure		409		{object}	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) register(c echo.Context) error {
	lg := c.Get("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = h.logger
	}

	var data request.RegisterRequest

	if err := c.Bind(&data); err != nil {
		log.Errorf("register: bind data error: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, "register: bind data error")
	}
	err := h.conform.Struct(context.Background(), &data)
	if err != nil {
		log.Errorf("conform data error: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, "register: conform data error")
	}
	if err = h.validator.Struct(data); err != nil {
		newerr := validate.ParseValidationError(err)
		log.Errorf("register: validate data error: %v", newerr)

		return echo.NewHTTPError(http.StatusUnprocessableEntity, newerr)
	}
	registerCommand, err := data.ToRegisterCommand(c.Request().Context())
	if err != nil {
		return h.handleError(log, err)
	}
	commandResult, err := h.authService.Register(registerCommand)
	if err != nil {
		return h.handleError(log, err)
	}
	return c.JSON(http.StatusCreated, mapper.ToTokenResponse(commandResult.Result))
}

// @Summary	Авторизация
// @Description	Вход
// @Tags			auth
// @Accept			json
// @Produce		json
// @Router			/api/v1/auth/login [post]
// @Param			request	body		request.LoginRequest	true	"body"
// @Success		200		{object}	response.TokenResponse
// @Failure		400		{object}	entities.DomainError
// @Failure		401		{object}	entities.DomainError
// @Failure		422		{object}	entities.DomainError
// @Failure		500		{object}	entities.DomainError
func (h *Route) login(c echo.Context) error {
	var data request.LoginRequest

	if err := c.Bind(&data); err != nil {
		h.logger.Errorf("bind data error: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, "failed to bind data")
	}
	err := h.conform.Struct(context.Background(), &data)
	if err != nil {
		h.logger.Errorf("conform data error: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, "conform data error")
	}
	if err := h.validator.Struct(data); err != nil {
		newerr := validate.ParseValidationError(err)
		h.logger.Errorf("validate data error: %v", newerr)

		return echo.NewHTTPError(http.StatusUnprocessableEntity, newerr)
	}
	loginCommand, err := data.ToAuthLoginCommand(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusUnprocessableEntity, err)
	}
	commandResult, err := h.authService.Login(loginCommand)
	if err != nil {
		return h.handleError(h.logger, err)
	}
	resp := mapper.ToTokenResponse(commandResult.Result)

	return c.JSON(http.StatusOK, resp)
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
