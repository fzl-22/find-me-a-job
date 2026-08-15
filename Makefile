install:
	@go mod download

build:
	@CGO_ENABLED=0 go build \
		-ldflags "-s -w" \
		-o bin/find-me-a-job \
		./cmd/find-me-a-job

run:
	@[ -f .env ] && export $$(cat .env | xargs); \
	go run ./cmd/find-me-a-job $(ARGS)

.PHONY: install build run