.PHONY: build serve clean all rebuild build-tiny

BINARY=main.wasm
SERVER_BINARY=server
GO_WASM_LIB=$(shell go env GOROOT)/lib/wasm
PORT=8080

build:
	@echo "Building WASM..."
	GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o $(BINARY) .
	@echo "Copying wasm_exec.js..."
	cp $(GO_WASM_LIB)/wasm_exec.js .
	@echo "Build complete!"

server:
	@echo "Building server..."
	go build -o $(SERVER_BINARY) ./cmd/server
	@echo "Server compiled!"

serve: server
	@echo "Starting server on http://localhost:$(PORT)"
	@echo "Press Ctrl+C to stop"
	./$(SERVER_BINARY)

all: build serve

rebuild: clean build serve

build-tiny:
	@echo "Building tiny WASM..."
	tinygo build -o main.wasm -target wasm -opt=z -no-debug ./main.go
	@echo "Copying wasm_exec.js..."
	cp $(GO_WASM_LIB)/wasm_exec.js .
	@echo "Build complete!"

clean:
	@echo "Cleaning..."
	rm -f $(BINARY) wasm_exec.js $(SERVER_BINARY)
	@echo "Clean complete!"

rebuild: clean build
