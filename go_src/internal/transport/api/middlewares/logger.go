package middlewares

import (
	"context"
	"fmt"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"go_src/internal/infra/logger"
)

func NewLogger(log *logger.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			req := c.Request()
			ctx := req.Context()
			reqID := c.Response().Header().Get(echo.HeaderXRequestID)
			ctx = context.WithValue(ctx, logger.RequestIDKey, reqID)
			c.SetRequest(req.WithContext(ctx))
			reqLogger := log.WithContext(ctx)
			c.Set("logger", reqLogger)

			start := time.Now().UTC()

			err := next(c)
			if err != nil {
				c.Error(err)
			}

			res := c.Response()

			fields := map[string]interface{}{
				"remote_ip":  c.RealIP(),
				"latency":    time.Since(start).String(),
				"host":       req.Host,
				"request":    fmt.Sprintf("%s %s", req.Method, req.RequestURI),
				"status":     res.Status,
				"size":       res.Size,
				"user_agent": req.UserAgent(),
			}

			id := req.Header.Get(echo.HeaderXRequestID)
			if id == "" {
				id = res.Header().Get(echo.HeaderXRequestID)
			}
			fields["request_id"] = id

			n := res.Status
			switch {
			case n >= 500:
				reqLogger.With(zap.Error(err)).Error("Server error", fields)
			case n >= 400:
				reqLogger.Warn("Client error", fields)
			case n >= 300:
				reqLogger.Info("Redirection", fields)
			default:
				reqLogger.Info("Success", fields)
			}
			return nil
		}
	}
}
