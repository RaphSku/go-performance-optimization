.PHONY: build
## Default build
build:
	cd $(PREFIX)server && go build -trimpath -o ../bin/server$(BINARY_SUFFIX) main.go 

.PHONY: build-unoptimized
## Unoptimized build
build-unoptimized:
	cd $(PREFIX)server && go build -trimpath -gcflags=all="-N -l" -o ../bin/server$(BINARY_SUFFIX) main.go

.PHONY: build-compact
## Compact build
build-compact:
	cd $(PREFIX)server && go build -trimpath -ldflags="-s -w" -o ../bin/server$(BINARY_SUFFIX) main.go
