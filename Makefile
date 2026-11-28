.PHONY: web build test clean

web:
	pnpm --dir web install --frozen-lockfile
	pnpm --dir web build

build: web
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/golinks ./cmd/golinks

test:
	go test ./...

clean:
	rm -rf bin web/dist/assets
