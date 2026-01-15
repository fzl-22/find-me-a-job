run:
	@[ -f .env ] && export $$(cat .env | xargs); go run cmd/main.go

.PHONY: run