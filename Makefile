BIN_NAME := hungarian_lottery
LINUX_BIN_NAME := $(BIN_NAME)_linux
SRC := main.go
BUILD_FLAGS := -ldflags="-s -w"

bench: 
	go test -bench=. -benchmem

test: 
	go test ./...

build: 
	@echo ">> Building binary for local system..."
	go build $(BUILD_FLAGS) -o $(BIN_NAME) main.go

build-linux: 
	@echo ">> Cross-compiling for Linux amd64..."
	GOOS=linux GOARCH=amd64 go build $(BUILD_FLAGS) -o $(LINUX_BIN_NAME) $(SRC)

.PHONY: bench test build build-linux