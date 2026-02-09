run:
	@go run ./app/main.go

build:
	@go build ./app/main.go

clean:
	go mod tidy && go fmt ./...

lint:
	@golangci-lint run \
		./config \
		./internal/... \
		./pkg/... \
		./test

up:
	docker compose -f ./docker-compose.yml up -d

down:
	docker compose -f ./docker-compose.yml down