.PHONY: run-http-server

HTTP_ADDR ?= 127.0.0.1:8081
export HTTP_ADDR

run-http-server:
	go run ./cmd/http_server