package mysql

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type gormLogger struct {
	logger Logger
}

func (l *gormLogger) LogMode(logger.LogLevel) logger.Interface { return l }
func (l *gormLogger) Info(context.Context, string, ...any)     {}
func (l *gormLogger) Warn(context.Context, string, ...any)     {}
func (l *gormLogger) Error(context.Context, string, ...any)    {}

func (l *gormLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	sql, rows := fc()
	latency := time.Since(begin).Seconds() * 1000
	fields := map[string]any{
		"sql":        sql,
		"rows":       rows,
		"latency_ms": latency,
	}

	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		fields["error"] = err.Error()
		l.logger.Error(ctx, "sql error", fields)
		return
	}
	l.logger.Info(ctx, "sql", fields)
}
