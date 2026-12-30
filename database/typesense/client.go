package typesense

import (
	"context"
	"errors"

	typesenseCrud "github.com/tx7do/go-crud/typesense"
	gwLog "github.com/tx7do/go-wind/log"

	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
)

// NewClient 创建 Typesense 客户端。
func NewClient(l *bLogger.Helper, cfg *conf.Bootstrap, opts ...typesenseCrud.Option) (*typesenseCrud.Client, error) {
	if cfg == nil || cfg.Data == nil || cfg.Data.Typesense == nil {
		return nil, errors.New("typesense config is nil")
	}

	var options []typesenseCrud.Option

	if l != nil {
		options = append(options, typesenseCrud.WithLogger(loggerBridge{h: l}))
	}
	if len(cfg.Data.Typesense.GetNodes()) > 0 {
		options = append(options, typesenseCrud.WithNodes(cfg.Data.Typesense.GetNodes()))
	} else if cfg.Data.Typesense.GetHost() != "" {
		options = append(options, typesenseCrud.WithHost(cfg.Data.Typesense.GetHost()))
	}
	if cfg.Data.Typesense.GetNearestNode() != "" {
		options = append(options, typesenseCrud.WithNearestNode(cfg.Data.Typesense.GetNearestNode()))
	}
	if cfg.Data.Typesense.GetApiKey() != "" {
		options = append(options, typesenseCrud.WithAPIKey(cfg.Data.Typesense.GetApiKey()))
	}
	if cfg.Data.Typesense.NumRetries != nil {
		options = append(options, typesenseCrud.WithNumRetries(int(cfg.Data.Typesense.GetNumRetries())))
	}
	if cfg.Data.Typesense.RetryInterval != nil {
		options = append(options, typesenseCrud.WithRetryInterval(cfg.Data.Typesense.GetRetryInterval().AsDuration()))
	}
	if cfg.Data.Typesense.HealthcheckInterval != nil {
		options = append(options, typesenseCrud.WithHealthcheckInterval(cfg.Data.Typesense.GetHealthcheckInterval().AsDuration()))
	}
	if cfg.Data.Typesense.ConnectionTimeout != nil {
		options = append(options, typesenseCrud.WithConnectionTimeout(cfg.Data.Typesense.GetConnectionTimeout().AsDuration()))
	}

	if opts != nil {
		options = append(options, opts...)
	}

	return typesenseCrud.NewClient(options...)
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
