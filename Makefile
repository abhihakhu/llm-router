.PHONY: build build-arm64 test lint bench-mock up down clean

BIN := bin
CMDS := router mockbackend loadgen

build:
	go build ./...
	@mkdir -p $(BIN)
	@for c in $(CMDS); do go build -o $(BIN)/$$c ./cmd/$$c; done

# Scholar-Spark nodes are aarch64.
build-arm64:
	@mkdir -p $(BIN)/linux-arm64
	@for c in $(CMDS); do GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o $(BIN)/linux-arm64/$$c ./cmd/$$c; done

test:
	go test -race ./...

lint:
	go vet ./...
	golangci-lint run

# Deterministic mock benchmark (safe for CI). Real GB10 benchmarks run on spark-batch.
bench-mock:
	go test -run '^$$' -bench . -benchtime 200x ./...

up:
	docker compose -f deploy/compose/docker-compose.yml up --build -d

down:
	docker compose -f deploy/compose/docker-compose.yml down

clean:
	rm -rf $(BIN)
