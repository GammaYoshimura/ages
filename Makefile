ARM64_BINARY := bin/edades-server-linux-arm64

.PHONY: build build-arm64 web test vet fmt lint check-core-pure hooks clean validate-data ascii ascii-mover

build:
	go build ./...

build-arm64:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o $(ARM64_BINARY) ./server/cmd/edades-server
	bash scripts/check-arm64.sh $(ARM64_BINARY)

web:
	npm --prefix client-web ci
	npm --prefix client-web run build

test:
	go test ./...

vet:
	go vet ./...

fmt:
	go fmt ./...

lint:
	golangci-lint run ./...

check-core-pure:
	go test -count=1 -run '^TestCorePurity$$' ./core

hooks:
	git config --local core.hooksPath scripts/hooks

validate-data:
	go run ./tools/validador-datos

ascii:
	go run ./tools/visor-ascii

ascii-mover:
	go run ./tools/visor-ascii -mover

clean:
	go clean ./...
	rm -f -- $(ARM64_BINARY)
