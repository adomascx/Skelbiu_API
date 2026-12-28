.PHONY: default build clean

OUTPUT_DIR = build
MAIN_DIR = ./cmd/api
EXEC_NAME = skelbiu-api
VERSION = 1.1.0

default: build

build: linux mac windows

	
linux:
	@echo "Building for $@..."
	mkdir -p $(OUTPUT_DIR)/

	GOOS=linux GOARCH=amd64 go build -o $(OUTPUT_DIR)/$(EXEC_NAME)_$(VERSION)_linux_amd64 $(MAIN_DIR)/
	GOOS=linux GOARCH=arm64 go build -o $(OUTPUT_DIR)/$(EXEC_NAME)_$(VERSION)_linux_arm64 $(MAIN_DIR)/
	
mac:
	@echo "Building for $@..."
	mkdir -p $(OUTPUT_DIR)/

	GOOS=darwin GOARCH=amd64 go build -o $(OUTPUT_DIR)/$(EXEC_NAME)_$(VERSION)_darwin_amd64 $(MAIN_DIR)/
	GOOS=darwin GOARCH=arm64 go build -o $(OUTPUT_DIR)/$(EXEC_NAME)_$(VERSION)_darwin_arm64 $(MAIN_DIR)/

windows:
	@echo "Building for $@..."
	mkdir -p $(OUTPUT_DIR)/

	GOOS=windows GOARCH=amd64 go build -o $(OUTPUT_DIR)/$(EXEC_NAME)_$(VERSION)_windows_amd64.exe $(MAIN_DIR)/

clean:
	rm -f $(OUTPUT_DIR)/$(EXEC_NAME)_*