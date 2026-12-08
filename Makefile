.PHONY: all deps build-linux build-windows clean

BUILD_FLAGS := -trimpath -ldflags="-s -w"

all: clean deps build-linux build-windows

deps:
	go mod download

build-linux:
	GOOS=linux GOARCH=amd64 go build $(BUILD_FLAGS) -o rg-downloader .

build-windows:
	GOOS=windows GOARCH=amd64 go build $(BUILD_FLAGS) -o rg-downloader.exe .

clean:
	rm -f rg-downloader rg-downloader.exe
