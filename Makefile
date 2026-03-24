.PHONY: build test clean

build:
	go build -o bin/medguard ./...

test:
	go test ./...

clean:
	rm -rf bin/
