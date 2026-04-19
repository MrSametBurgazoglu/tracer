.PHONY: proto orm build run-server run-example test docs

proto:
	mkdir -p gen/tracerv1
	protoc --proto_path=proto \
		--go_out=gen --go_opt=paths=source_relative \
		--go-grpc_out=gen --go-grpc_opt=paths=source_relative \
		proto/common.proto proto/ingest.proto proto/query.proto
	mv gen/*.pb.go gen/tracerv1/

orm:
	go run generate/main.go

build:
	go build ./...

run-server:
	go run ./cmd/main.go

run-example:
	go run examples/basic/main.go

test:
	go test ./... -v -race -coverprofile=coverage.out

docs:
	cd docs && make html
