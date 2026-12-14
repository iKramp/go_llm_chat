testing with qwen 3 1.7B-Q4_K_M
https://huggingface.co/unsloth/Qwen3-1.7B-GGUF/blob/main/Qwen3-1.7B-Q4_K_M.gguf

Most of the following is done with make:
`make setup`, `make build_proto` and `make build`

manual setup:
```bash
git submodule update --init --recursive
cd llama-go
make libbinding.a
```

manual build:
```bash
go build -o bin/client ./cmd/client
go build -o bin/gateway ./cmd/gateway
go build -o bin/inference_server ./cmd/inference_server
go build -o bin/storage ./cmd/storage
```

run with ./bin/client or `go run ./cmd/client`

Gateway runs at 50051
