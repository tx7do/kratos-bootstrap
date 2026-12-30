module github.com/tx7do/kratos-bootstrap/logger/fluent

go 1.26.0

replace (
	github.com/tx7do/kratos-bootstrap/api => ../../api
	github.com/tx7do/kratos-bootstrap/logger => ../
)

require (
	github.com/fluent/fluent-logger-golang v1.10.2
	github.com/tx7do/kratos-bootstrap/api v0.0.46
	github.com/tx7do/kratos-bootstrap/logger v0.1.3
)

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/go-kratos/kratos/v2 v2.9.2 // indirect
	github.com/philhofer/fwd v1.2.1 // indirect
	github.com/tinylib/msgp v1.6.5 // indirect
	go.opentelemetry.io/otel v1.48.0 // indirect
	go.opentelemetry.io/otel/trace v1.48.0 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)
