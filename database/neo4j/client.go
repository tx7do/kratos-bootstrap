package neo4j

import (
	"errors"

	neo4jCrud "github.com/tx7do/go-crud/neo4j"

	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
)

// NewClient 创建 Neo4j 客户端。
func NewClient(cfg *conf.Bootstrap, opts ...neo4jCrud.Option) (*neo4jCrud.Client, error) {
	if cfg == nil || cfg.Data == nil || cfg.Data.Neo4J == nil {
		return nil, errors.New("neo4j config is nil")
	}

	var options []neo4jCrud.Option

	if cfg.Data.Neo4J.GetUri() != "" {
		options = append(options, neo4jCrud.WithURI(cfg.Data.Neo4J.GetUri()))
	}
	if cfg.Data.Neo4J.GetUsername() != "" || cfg.Data.Neo4J.GetPassword() != "" {
		options = append(options, neo4jCrud.WithBasicAuth(
			cfg.Data.Neo4J.GetUsername(),
			cfg.Data.Neo4J.GetPassword(),
			cfg.Data.Neo4J.GetRealm(),
		))
	}

	if opts != nil {
		options = append(options, opts...)
	}

	return neo4jCrud.NewClient(options...)
}
