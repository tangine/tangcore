TANGO ?= tango

.PHONY: generate
generate:
	$(TANGO) gen tango -t go -o go/internal
