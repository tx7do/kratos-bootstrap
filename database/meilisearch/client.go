package meilisearch

import (
	"context"
	"errors"

	meilisearchCrud "github.com/tx7do/go-crud/meilisearch"
	gwLog "github.com/tx7do/go-wind/log"

	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
)

// NewClient 创建 Meilisearch 客户端。
func NewClient(l *bLogger.Helper, cfg *conf.Bootstrap, opts ...meilisearchCrud.Option) (*meilisearchCrud.Client, error) {
	if cfg == nil || cfg.Data == nil || cfg.Data.Meilisearch == nil {
		return nil, errors.New("meilisearch config is nil")
	}

	var options []meilisearchCrud.Option

	if l != nil {
		options = append(options, meilisearchCrud.WithLogger(loggerBridge{h: l}))
	}
	if cfg.Data.Meilisearch.GetHost() != "" {
		options = append(options, meilisearchCrud.WithHost(cfg.Data.Meilisearch.GetHost()))
	}
	if cfg.Data.Meilisearch.GetApiKey() != "" {
		options = append(options, meilisearchCrud.WithAPIKey(cfg.Data.Meilisearch.GetApiKey()))
	}
	if cfg.Data.Meilisearch.GetPrimaryKey() != "" {
		options = append(options, meilisearchCrud.WithPrimaryKey(cfg.Data.Meilisearch.GetPrimaryKey()))
	}
	if cfg.Data.Meilisearch.WaitForWrite != nil {
		options = append(options, meilisearchCrud.WithWaitForWrite(cfg.Data.Meilisearch.GetWaitForWrite()))
	}
	if cfg.Data.Meilisearch.WaitInterval != nil {
		options = append(options, meilisearchCrud.WithWaitInterval(cfg.Data.Meilisearch.GetWaitInterval().AsDuration()))
	}
	if cfg.Data.Meilisearch.WaitTimeout != nil {
		options = append(options, meilisearchCrud.WithWaitTimeout(cfg.Data.Meilisearch.GetWaitTimeout().AsDuration()))
	}

	if opts != nil {
		options = append(options, opts...)
	}

	return meilisearchCrud.NewClient(options...)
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
