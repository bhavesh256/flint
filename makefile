.PHONY: build run clean

build:
	@go build -o flint ./cmd/flint

run: build
	@./flint

clean:
	@rm -f flint