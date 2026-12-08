testing with qwen 3 1.7B-Q4_K_M
https://huggingface.co/unsloth/Qwen3-1.7B-GGUF/blob/main/Qwen3-1.7B-Q4_K_M.gguf

build:
```bash
go build -o bin/client ./cmd/client
go build -o bin/gateway ./cmd/gateway
go build -o bin/inference_server ./cmd/inference_server
go build -o bin/storage ./cmd/storage
```

run with ./bin/client or `go run ./cmd/client`
