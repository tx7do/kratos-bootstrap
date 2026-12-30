module github.com/tx7do/kratos-bootstrap/database/typesense

go 1.26.11

replace github.com/tx7do/kratos-bootstrap/api => ../../api

replace github.com/tx7do/kratos-bootstrap/logger => ../../logger

require (
	github.com/tx7do/go-crud/typesense v0.0.2
	github.com/tx7do/go-wind v0.0.3
	github.com/tx7do/kratos-bootstrap/api v0.0.46
	github.com/tx7do/kratos-bootstrap/logger v0.1.3
)

require (
	github.com/apapsch/go-jsonmerge/v2 v2.0.0 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/go-kratos/kratos/v2 v2.9.2 // indirect
	github.com/google/gnostic v0.7.1 // indirect
	github.com/google/gnostic-models v0.7.3 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/jinzhu/copier v0.4.0 // indirect
	github.com/oapi-codegen/runtime v1.11.0 // indirect
	github.com/sony/gobreaker v1.0.0 // indirect
	github.com/tx7do/go-crud/api v0.0.8 // indirect
	github.com/tx7do/go-crud/pagination v0.1.1 // indirect
	github.com/tx7do/go-crud/viewer v0.0.10 // indirect
	github.com/tx7do/go-utils v1.1.46 // indirect
	github.com/tx7do/go-utils/mapper v0.0.4 // indirect
	github.com/tx7do/go-wind-plugins/encoding v0.0.1 // indirect
	github.com/tx7do/go-wind-plugins/encoding/json v0.0.1 // indirect
	github.com/typesense/typesense-go/v4 v4.0.0-rc.2 // indirect
	go.einride.tech/aip v0.87.0 // indirect
	go.opentelemetry.io/otel v1.48.0 // indirect
	go.opentelemetry.io/otel/trace v1.48.0 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	google.golang.org/genproto/googleapis/api v0.0.0-20261221170044-6871568f69e5 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261221170044-6871568f69e5 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)
