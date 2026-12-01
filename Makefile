.PHONY: css run build test

node_modules: package.json
	npm install
	@touch node_modules

css: node_modules
	npm run css

run: css
	go run ./cmd/cuydown

build: css
	go build -o bin/cuydown ./cmd/cuydown

test:
	go test ./...
