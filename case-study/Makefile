PREFIX ?=
ifeq ($(OPT),true)
	PREFIX = opt_
endif

BINARY_SUFFIX ?=
ifeq ($(OPT),true)
	BINARY_SUFFIX = -optimized
endif

.PHONY: default
default: help

.PHONY: start-server
## Starts server locally
start-server:
	cd $(PREFIX)server && go run main.go

include Build.mk
include API.mk
include Pprof.mk

.PHONY: help
help:
	@echo "----------------------------------"
	@echo "Welcome to make! Enjoy the flight."
	@echo "Makefile - make [\033[38;5;154mtarget\033[0m]"
	@echo "----------------------------------"
	@echo
	@echo "Targets:"
	@awk '/^[a-zA-z\-_0-9%:\\]+/ { \
		description = match(descriptionLine, /^## (.*)/); \
		if (description) { \
			target = $$1; \
			description = substr(descriptionLine, RSTART + 3, RLENGTH); \
			gsub("\\\\", "", target); \
			gsub(":+$$", "", target); \
			printf "    \033[38;5;154m%-30s\033[0m %s\n", target, description; \
		} \
	} \
	{ descriptionLine = $$0 }' $(MAKEFILE_LIST) | sort -u
	@printf "\n"
