PORT ?= 10200
CONTENT ?=
SEARCH ?=
REGEX ?=

.PHONY: get-messages
## Get messages from server
get-messages:
	curl -X GET http://localhost:$(PORT)/api/v1/messages

.PHONY: post-message
## Post message to server
post-message:
ifeq ($(CONTENT),)
	$(error Need to pass CONTENT as argument!)
endif
	curl -X POST http://localhost:$(PORT)/api/v1/message \
		-H "Content-Type: application/json" \
		--data '{"message": {"content": "$(CONTENT)"}}'

.PHONY: filter-messages
## Filters messages from server based on search string
filter-messages:
	curl -X GET http://localhost:$(PORT)/api/v1/filter/messages?contains=$(SEARCH)

.PHONY: filter-messages-regex
## Filter messages from server based on regex pattern
filter-messages-regex:
	curl -X GET http://localhost:$(PORT)/api/v1/filter/messages?regex=$(REGEX)

.PHONY: count-words
## Counting words across messages and returning words with their frequencies
count-words:
	curl -X GET http://localhost:$(PORT)/api/v1/count/words