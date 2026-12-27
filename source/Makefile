.PHONY: generate test vet build run check assetcheck assetlint levelcheck

REPO_ROOT := $(shell git rev-parse --show-toplevel)
RAW_ASSETS := $(REPO_ROOT)/assets

generate:
	go generate ./assets ./shaders

test:
	go test ./...

vet:
	go vet ./...

build:
	go build -o build/gokeen ./cmd/gokeen
	go build -o build/gokeen-assetconv ./cmd/gokeen-assetconv
	go build -o build/gokeen-assetimport ./cmd/gokeen-assetimport
	go build -o build/gokeen-assetcheck ./cmd/gokeen-assetcheck
	go build -o build/gokeen-levelcheck ./cmd/gokeen-levelcheck

run:
	go run ./cmd/gokeen

assetcheck:
	go run ./cmd/gokeen-assetcheck

assetlint:
	go run ./cmd/gokeen-assetimport lint --blender blender $(RAW_ASSETS)/enemies/*/*.blend

levelcheck:
	go run ./cmd/gokeen-levelcheck

check: generate test vet build assetlint assetcheck levelcheck
