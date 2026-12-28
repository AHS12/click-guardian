# Shortcuts for the scripts, which also work without make. "make" lists them.

.PHONY: help dev build test release

ifeq ($(OS),Windows_NT)
SHELL := cmd.exe
.SHELLFLAGS := /c
endif

help:
	@echo make dev      build and open the app, with settings of its own
	@echo make build    build both programs into dist/dev
	@echo make test     check and test the code
	@echo make release  build the installers for this system into dist/release

test:
	go vet ./...
	go test ./...

ifeq ($(OS),Windows_NT)
dev:
	scripts\dev.bat
build:
	scripts\build.bat
release:
	scripts\release-build.bat
else
dev: build
	dist/dev/click-guardian-background --close --data-dir "$(CURDIR)/dist/dev/data"
	dist/dev/click-guardian --data-dir "$(CURDIR)/dist/dev/data"
build:
	bash scripts/build.sh
ifeq ($(shell uname -s),Darwin)
release:
	bash build/darwin/package.sh
else
release:
	bash build/linux/package.sh
endif
endif
