package logger

import (
	"context"
	"os"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"go_src/internal/infra/config"
)

type Logger struct {
	Zap *zap.Logger
	*zap.SugaredLogger
	Name string
}

func NewLogger(cfg *config.Config) (*Logger, error) {
	var l Logger
	l.Name = "main"
	lvl := zap.InfoLevel
	if cfg.Debug {
		lvl = zap.DebugLevel
	}
	encoderCfg := zapcore.EncoderConfig{
		TimeKey:        "ts",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}
	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderCfg),
		zapcore.AddSync(os.Stdout),
		lvl,
	)

	z := zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1))
	l.Zap = z
	l.SugaredLogger = z.Sugar()
	return &l, nil
}

type contextKey string

const (
	RequestIDKey contextKey = "request_id"
)

func (l *Logger) WithContext(ctx context.Context) *Logger {
	if ctx == nil {
		return l
	}

	var fields []zap.Field

	if reqID, ok := ctx.Value(RequestIDKey).(string); ok && reqID != "" {
		fields = append(fields, zap.String("request_id", reqID))
	}

	if len(fields) == 0 {
		return l
	}
	z := l.Zap.With(fields...)
	return &Logger{
		Zap:           z,
		SugaredLogger: z.Sugar(),
		Name:          l.Name,
	}
}

type ZapGooseAdapter struct{ Zap *zap.Logger }

func (a *ZapGooseAdapter) Printf(format string, args ...any) {
	a.Zap.Sugar().Infof(format, args...)
}

func (a *ZapGooseAdapter) Fatalf(format string, args ...any) {
	a.Zap.Sugar().Fatalf(format, args...)
}

type PgxAdapter struct {
	Log *zap.SugaredLogger
}
type SQLKey struct {
	key string
}
type SQLQ struct {
	sql  string
	args []any
}

func (tracer *PgxAdapter) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	ctx = context.WithValue(ctx, SQLKey{key: "sql"}, SQLQ{sql: data.SQL, args: data.Args})
	return ctx
}

func (tracer *PgxAdapter) TraceQueryEnd(ctx context.Context, conn *pgx.Conn, data pgx.TraceQueryEndData) {
	sql := ctx.Value(SQLKey{key: "sql"}).(SQLQ)
	tracer.Log.Infof("%v\n%s\n%v", data.CommandTag, sql.sql, sql.args)
}
