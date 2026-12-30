module github.com/tx7do/kratos-bootstrap/database/nebula

go 1.26.3

replace github.com/tx7do/kratos-bootstrap/api => ../../api

replace github.com/tx7do/kratos-bootstrap/logger => ../../logger

require (
	github.com/tx7do/go-crud/nebula v0.0.1
	github.com/tx7do/go-wind v0.0.3
	github.com/tx7do/kratos-bootstrap/api v0.0.46
	github.com/tx7do/kratos-bootstrap/logger v0.1.3
)

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/go-kratos/kratos/v2 v2.9.2 // indirect
	github.com/jinzhu/copier v0.4.0 // indirect
	github.com/tx7do/go-crud/viewer v0.0.10 // indirect
	github.com/tx7do/go-utils/mapper v0.0.4 // indirect
	github.com/vesoft-inc/fbthrift v0.0.0-20230214024353-fa2f34755b28 // indirect
	github.com/vesoft-inc/nebula-go/v3 v3.8.0 // indirect
	go.opentelemetry.io/otel v1.46.0 // indirect
	go.opentelemetry.io/otel/trace v1.46.0 // indirect
	golang.org/x/net v0.33.0 // indirect
	golang.org/x/text v0.21.0 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)
