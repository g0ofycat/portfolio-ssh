BINARY := portfolio-ssh

.PHONY: build run fmt test clean docker

build:
	go build -trimpath -o $(BINARY) .

run:
	PORT=2222 go run .

fmt:
	gofmt -w *.go

test:
	go test ./...

clean:
	rm -f $(BINARY) host_key host_key.pub

docker:
	docker compose up --build
