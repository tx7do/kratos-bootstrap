package weaviate

import (
	"errors"

	weaviateCrud "github.com/tx7do/go-crud/weaviate"

	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
)

// NewClient 创建 Weaviate 客户端。
func NewClient(cfg *conf.Bootstrap, opts ...weaviateCrud.Option) (*weaviateCrud.Client, error) {
	if cfg == nil || cfg.Data == nil || cfg.Data.Weaviate == nil {
		return nil, errors.New("weaviate config is nil")
	}

	var options []weaviateCrud.Option

	if cfg.Data.Weaviate.GetHost() != "" {
		options = append(options, weaviateCrud.WithHost(cfg.Data.Weaviate.GetHost()))
	}
	if cfg.Data.Weaviate.GetScheme() != "" {
		options = append(options, weaviateCrud.WithScheme(cfg.Data.Weaviate.GetScheme()))
	}
	if len(cfg.Data.Weaviate.GetHeaders()) > 0 {
		options = append(options, weaviateCrud.WithHeaders(cfg.Data.Weaviate.GetHeaders()))
	}

	if opts != nil {
		options = append(options, opts...)
	}

	return weaviateCrud.NewClient(options...)
}
