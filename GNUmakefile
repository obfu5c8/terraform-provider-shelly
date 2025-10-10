
mkfile_path := $(abspath $(lastword $(MAKEFILE_LIST)))
ROOT := $(dir $(mkfile_path))


default: fmt lint install generate

build:
	go build -v ./...
	go build -v -o bin/terraform-provider-shelly

build-local:
	go build -v -o bin/terraform-provider-shelly 

install: build
	go install -v ./...

lint:
	golangci-lint run

generate:
	cd pkg/shelly/rpc/gen; go run .
	cd tools; go generate ./...

fmt:
	gofmt -s -w -e .

test:
	go test -v -cover -timeout=120s -parallel=10 ./...

testacc:
	TF_ACC=1 go test -v -cover -timeout 120m ./...


.PHONY: fmt lint test testacc build install generate tools
