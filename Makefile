BINARY := ellipal-seed
PKG := ./...

.PHONY: build test fmt vet lint clean

build:
	go build -o bin/$(BINARY) .

test:
	go test $(PKG)

fmt:
	gofmt -l -w .

vet:
	go vet $(PKG)

lint: fmt vet test

clean:
	rm -rf bin dist coverage.txt
