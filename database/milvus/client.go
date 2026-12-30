package milvus

import (
	"errors"

	milvusCrud "github.com/tx7do/go-crud/milvus"

	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
)

// NewClient 创建 Milvus 客户端。
func NewClient(cfg *conf.Bootstrap, opts ...milvusCrud.Option) (*milvusCrud.Client, error) {
	if cfg == nil || cfg.Data == nil || cfg.Data.Milvus == nil {
		return nil, errors.New("milvus config is nil")
	}

	var options []milvusCrud.Option

	if cfg.Data.Milvus.GetAddress() != "" {
		options = append(options, milvusCrud.WithAddress(cfg.Data.Milvus.GetAddress()))
	}
	if cfg.Data.Milvus.GetUsername() != "" {
		options = append(options, milvusCrud.WithUsername(cfg.Data.Milvus.GetUsername()))
	}
	if cfg.Data.Milvus.GetPassword() != "" {
		options = append(options, milvusCrud.WithPassword(cfg.Data.Milvus.GetPassword()))
	}
	if cfg.Data.Milvus.GetApiKey() != "" {
		options = append(options, milvusCrud.WithAPIKey(cfg.Data.Milvus.GetApiKey()))
	}
	if cfg.Data.Milvus.GetDbName() != "" {
		options = append(options, milvusCrud.WithDBName(cfg.Data.Milvus.GetDbName()))
	}

	if opts != nil {
		options = append(options, opts...)
	}

	return milvusCrud.NewClient(options...)
}
