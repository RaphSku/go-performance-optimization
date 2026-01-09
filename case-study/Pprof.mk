SECONDS ?= 30
PPROF_TRACE_SECONDS ?= 5
PPROF_SERVER_PORT ?= 10201
PPROF_CPU_UI_PORT ?= 10300
PPROF_ALLOCATIONS_UI_PORT ?= 10301

.PHONY: create-cpu-profile
## Get CPU Profile from server
create-cpu-profile:
	curl http://localhost:$(PPROF_SERVER_PORT)/debug/pprof/profile?seconds=$(SECONDS) > ./profiles/cpu$(BINARY_SUFFIX).pprof
	go tool pprof -http=:$(PPROF_CPU_UI_PORT) -source_path=$(PWD)/$(PREFIX)server ./bin/server$(BINARY_SUFFIX) ./profiles/cpu$(BINARY_SUFFIX).pprof

.PHONY: pprof-allocations
## Starts pprof UI (allocations)
pprof-allocations:
	go tool pprof -source_path=$(PWD)/$(PREFIX)server -http=:$(PPROF_ALLOCATIONS_UI_PORT) http://localhost:$(PPROF_SERVER_PORT)/debug/pprof/allocs

.PHONY: trace
## Starts trace UI
trace:
	curl http://localhost:$(PPROF_SERVER_PORT)/debug/pprof/trace?seconds=$(PPROF_TRACE_SECONDS) > ./profiles/trace$(BINARY_SUFFIX).out
	go tool trace ./bin/server$(BINARY_SUFFIX) ./profiles/trace$(BINARY_SUFFIX).out
