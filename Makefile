ifeq (run,$(firstword $(MAKECMDGOALS)))
  RUN_ARGS := $(wordlist 2,$(words $(MAKECMDGOALS)),$(MAKECMDGOALS))
  $(eval $(RUN_ARGS):;@:)
endif

.PHONY: build
build:
	mkdir -p bin
	go build -o ./bin/aero ./cmd/aero

.PHONY: run
run:
	go run ./cmd/aero $(RUN_ARGS)

.PHONY: fmt
fmt:
	gofmt -w .
