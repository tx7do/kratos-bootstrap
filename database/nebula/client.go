package nebula

import (
	"context"
	"errors"

	nebulaCrud "github.com/tx7do/go-crud/nebula"
	gwLog "github.com/tx7do/go-wind/log"

	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
)

// NewClient 创建 NebulaGraph 客户端。
func NewClient(l *bLogger.Helper, cfg *conf.Bootstrap, opts ...nebulaCrud.Option) (*nebulaCrud.Client, error) {
	if cfg == nil || cfg.Data == nil || cfg.Data.Nebula == nil {
		return nil, errors.New("nebula config is nil")
	}

	var options []nebulaCrud.Option

	if l != nil {
		options = append(options, nebulaCrud.WithLogger(loggerBridge{h: l}))
	}
	if len(cfg.Data.Nebula.GetHosts()) > 0 {
		options = append(options, nebulaCrud.WithHostAddresses(cfg.Data.Nebula.GetHosts()))
	}
	if cfg.Data.Nebula.GetUsername() != "" {
		options = append(options, nebulaCrud.WithUsername(cfg.Data.Nebula.GetUsername()))
	}
	if cfg.Data.Nebula.GetPassword() != "" {
		options = append(options, nebulaCrud.WithPassword(cfg.Data.Nebula.GetPassword()))
	}
	if cfg.Data.Nebula.GetSpace() != "" {
		options = append(options, nebulaCrud.WithSpace(cfg.Data.Nebula.GetSpace()))
	}
	if cfg.Data.Nebula.Timeout != nil {
		options = append(options, nebulaCrud.WithTimeout(cfg.Data.Nebula.GetTimeout().AsDuration()))
	}
	if cfg.Data.Nebula.MaxConnPoolSize != nil {
		options = append(options, nebulaCrud.WithMaxConnPoolSize(int(cfg.Data.Nebula.GetMaxConnPoolSize())))
	}

	if opts != nil {
		options = append(options, opts...)
	}

	return nebulaCrud.NewClient(options...)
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
