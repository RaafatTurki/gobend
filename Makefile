APP_NAME := gobend
CMD_DIR := ./cmd/api

.PHONY: help run build clean fmt tidy

help:
	@printf "Usage:\n"
	@printf "  make run     Run the API locally\n"
	@printf "  make build   Build the API binary\n"
	@printf "  make clean   Remove build artifacts\n"
	@printf "  make fmt     Format Go files\n"
	@printf "  make tidy    Tidy go.mod/go.sum\n"

run:
	@bash -c 'stty -echoctl 2>/dev/null || true; trap "stty echoctl 2>/dev/null; exit 0" INT TERM; trap "stty echoctl 2>/dev/null" EXIT; go run $(CMD_DIR)'

build:
	go build -o bin/$(APP_NAME) $(CMD_DIR)

clean:
	rm -rf bin

fmt:
	gofmt -w .
	@rg --files -g '*.go' | xargs -r -n 20 perl -pi -e 's/\\t/    /g'

tidy:
	go mod tidy
