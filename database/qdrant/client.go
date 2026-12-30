package qdrant

import (
	"crypto/tls"
	"errors"

	qdrantCrud "github.com/tx7do/go-crud/qdrant"
	tlsUtils "github.com/tx7do/go-utils/tls"

	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
)

// NewClient 创建 Qdrant 客户端。
func NewClient(cfg *conf.Bootstrap, opts ...qdrantCrud.Option) (*qdrantCrud.Client, error) {
	if cfg == nil || cfg.Data == nil || cfg.Data.Qdrant == nil {
		return nil, errors.New("qdrant config is nil")
	}

	var options []qdrantCrud.Option

	if cfg.Data.Qdrant.GetHost() != "" {
		options = append(options, qdrantCrud.WithHost(cfg.Data.Qdrant.GetHost()))
	}
	if cfg.Data.Qdrant.Port != nil {
		options = append(options, qdrantCrud.WithPort(int(cfg.Data.Qdrant.GetPort())))
	}
	if cfg.Data.Qdrant.GetApiKey() != "" {
		options = append(options, qdrantCrud.WithAPIKey(cfg.Data.Qdrant.GetApiKey()))
	}
	if cfg.Data.Qdrant.UseTls != nil {
		options = append(options, qdrantCrud.WithTLS(cfg.Data.Qdrant.GetUseTls()))
	}
	if cfg.Data.Qdrant.Tls != nil {
		tlsCfg, err := loadClientTlsConfig(cfg.Data.Qdrant.Tls)
		if err != nil {
			return nil, err
		}
		if tlsCfg != nil {
			options = append(options, qdrantCrud.WithTLSConfig(tlsCfg))
		}
	}

	if opts != nil {
		options = append(options, opts...)
	}

	return qdrantCrud.NewClient(options...)
}

func loadClientTlsConfig(cfg *conf.TLS) (*tls.Config, error) {
	if cfg == nil {
		return nil, nil
	}

	var tlsCfg *tls.Config
	var err error

	if cfg.File != nil {
		tlsCfg, err = tlsUtils.LoadClientTlsConfigFile(
			cfg.File.GetKeyPath(),
			cfg.File.GetCertPath(),
			cfg.File.GetCaPath(),
		)
	} else if cfg.Config != nil {
		tlsCfg, err = tlsUtils.LoadClientTlsConfigString(
			cfg.Config.GetKeyPem(),
			cfg.Config.GetCertPem(),
			cfg.Config.GetCaPem(),
		)
	}
	if err == nil && tlsCfg != nil {
		tlsCfg.InsecureSkipVerify = cfg.InsecureSkipVerify
	}

	return tlsCfg, err
}
