TANGDOWN ?= tangdown

.PHONY: generate
generate:
	$(TANGDOWN) gen tangdown -t go -o go/internal
