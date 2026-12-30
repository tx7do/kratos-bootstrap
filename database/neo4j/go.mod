module github.com/tx7do/kratos-bootstrap/database/neo4j

go 1.26.3

replace github.com/tx7do/kratos-bootstrap/api => ../../api

require (
	github.com/tx7do/go-crud/neo4j v0.0.3
	github.com/tx7do/kratos-bootstrap/api v0.0.46
)

require (
	github.com/jinzhu/copier v0.4.0 // indirect
	github.com/neo4j/neo4j-go-driver/v5 v5.28.7 // indirect
	github.com/tx7do/go-crud/viewer v0.0.10 // indirect
	github.com/tx7do/go-utils/mapper v0.0.4 // indirect
	github.com/tx7do/go-wind v0.0.3 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)
