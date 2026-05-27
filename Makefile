.PHONY: build-cloud-whitelist tidy

# Build for current OS (run on Windows)
build-cloud-whitelist:
	go build -ldflags="-H windowsgui" -o bin/cloud-whitelist.exe ./cmd/cloud_whitelist

build-cloud-whitelist-cli:
	go build -o bin/cloud-whitelist-cli.exe ./cmd/cloud_whitelist_cli

# Cross-compile for Windows (run from Linux/Mac)
build-cloud-whitelist-windows:
	GOOS=windows GOARCH=amd64 CGO_ENABLED=1 CC=x86_64-w64-mingw32-gcc \
		go build -ldflags="-H windowsgui" -o bin/cloud-whitelist.exe ./cmd/cloud_whitelist

tidy:
	go mod tidy
