.PHONY: build test race vet clean

build:
	go build -o bin/philosophers ./cmd/philosophers

test:
	go test -v ./...

race:
	go test -race -count=5 -v ./...

vet:
	go vet ./...

clean:
	rm -rf bin/ coverage.out