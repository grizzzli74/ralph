# Кросс-сборка без CGO — статические бинарники для Linux, macOS, Windows.
DIST_DIR := dist
BUILD_FLAGS := -trimpath -ldflags="-s -w"

.PHONY: build dist clean test

build:
	go build $(BUILD_FLAGS) -o ralph ./cmd/ralph

dist:
	mkdir -p $(DIST_DIR)
	GOOS=linux   GOARCH=amd64  CGO_ENABLED=0 go build $(BUILD_FLAGS) -o $(DIST_DIR)/ralph-linux-amd64 ./cmd/ralph
	GOOS=linux   GOARCH=arm64  CGO_ENABLED=0 go build $(BUILD_FLAGS) -o $(DIST_DIR)/ralph-linux-arm64 ./cmd/ralph
	GOOS=darwin  GOARCH=amd64  CGO_ENABLED=0 go build $(BUILD_FLAGS) -o $(DIST_DIR)/ralph-darwin-amd64 ./cmd/ralph
	GOOS=darwin  GOARCH=arm64  CGO_ENABLED=0 go build $(BUILD_FLAGS) -o $(DIST_DIR)/ralph-darwin-arm64 ./cmd/ralph
	GOOS=windows GOARCH=amd64  CGO_ENABLED=0 go build $(BUILD_FLAGS) -o $(DIST_DIR)/ralph-windows-amd64.exe ./cmd/ralph

clean:
	rm -rf $(DIST_DIR) ralph

test:
	go test ./...
