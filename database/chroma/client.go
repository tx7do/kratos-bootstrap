package chroma

import (
	"context"
	"errors"

	chromaCrud "github.com/tx7do/go-crud/chroma"
	gwLog "github.com/tx7do/go-wind/log"

	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
)

// NewClient 创建 Chroma 客户端。
func NewClient(l *bLogger.Helper, cfg *conf.Bootstrap, opts ...chromaCrud.Option) (*chromaCrud.Client, error) {
	if cfg == nil || cfg.Data == nil || cfg.Data.Chroma == nil {
		return nil, errors.New("chroma config is nil")
	}

	var options []chromaCrud.Option

	if l != nil {
		options = append(options, chromaCrud.WithLogger(loggerBridge{h: l}))
	}
	if cfg.Data.Chroma.GetHost() != "" {
		options = append(options, chromaCrud.WithHost(cfg.Data.Chroma.GetHost()))
	}
	if cfg.Data.Chroma.GetApiKey() != "" {
		options = append(options, chromaCrud.WithAPIKey(cfg.Data.Chroma.GetApiKey()))
	}
	if cfg.Data.Chroma.GetTenant() != "" {
		options = append(options, chromaCrud.WithTenant(cfg.Data.Chroma.GetTenant()))
	}
	if cfg.Data.Chroma.GetDatabase() != "" {
		options = append(options, chromaCrud.WithDatabase(cfg.Data.Chroma.GetDatabase()))
	}
	if cfg.Data.Chroma.Timeout != nil {
		options = append(options, chromaCrud.WithTimeout(cfg.Data.Chroma.GetTimeout().AsDuration()))
	}

	if opts != nil {
		options = append(options, opts...)
	}

	return chromaCrud.NewClient(options...)
}

type loggerBridge struct {
	h *bLogger.Helper
}

func (b loggerBridge) Debug(ctx context.Context, msg string, args ...any) {
	b.h.Debugf(ctx, msg, args...)
}

func (b loggerBridge) Info(ctx context.Context, msg string, args ...any) {
	b.h.Infof(ctx, msg, args...)
}

func (b loggerBridge) Warn(ctx context.Context, msg string, args ...any) {
	b.h.Warnf(ctx, msg, args...)
}

func (b loggerBridge) Error(ctx context.Context, msg string, args ...any) {
	b.h.Errorf(ctx, msg, args...)
}

func (b loggerBridge) Enabled(_ gwLog.Level) bool {
	return true
}

func (b loggerBridge) With(args ...any) gwLog.Logger {
	return b
}
