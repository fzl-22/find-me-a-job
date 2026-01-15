install:
	@go mod download

build:
	@CGO_ENABLED=0 GOOS=linux go build \
		-ldflags "-s -w" \
		-o bin/find-me-a-job \
		./cmd/main.go

run:
	@[ -f .env ] && export $$(cat .env | xargs); \
	go run cmd/main.go

.PHONY: install build run