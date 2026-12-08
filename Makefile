
.PHONY: all setup build run clean

all: setup build build_proto

setup:
	git submodule update --init --recursive
	cd llama-go && make libbinding.a

build:
	cd llama-go && \
	export LIBRARY_PATH="$$PWD$${LIBRARY_PATH:+:$$LIBRARY_PATH}" && \
	export C_INCLUDE_PATH="$$PWD$${C_INCLUDE_PATH:+:$$C_INCLUDE_PATH}" && \
	cd .. && \
	go build -o bin/client ./cmd/client && \
	go build -o bin/gateway ./cmd/gateway && \
	go build -o bin/inference_server ./cmd/inference_server && \
	go build -o bin/storage ./cmd/storage

build_proto:
	export PATH=$$PATH:$(shell go env GOPATH)/bin && \
	go generate ./internal/messaging

run: build
	./bin/client

clean:
	rm -rf bin

