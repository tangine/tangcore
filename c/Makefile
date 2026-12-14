NAME    := tango
VERSION := 0.10.0

CC      ?= cc

# The local toulmin/c port (the same local-path dependency as tangostd/c).
TOULMIN     ?= ../../toulmin/c
TOULMIN_LIB := $(TOULMIN)/libtoulmin.a

CFLAGS  ?= -std=c11 -O2 -Wall -Wextra -Werror
CFLAGS  += -I$(TOULMIN)/include
LDLIBS  := -lm

SRC    := $(wildcard src/*.c)
OBJ    := $(patsubst src/%.c,build/obj/%.o,$(SRC))
LIBOBJ := $(filter-out build/obj/main.o,$(OBJ))

.PHONY: build test clean

build: build/tango

$(TOULMIN_LIB):
	$(MAKE) -C $(TOULMIN) build

build/obj/gen.o: build/runtime.inc

build/runtime.inc: src/runtime.h
	@mkdir -p build
	od -An -v -tu1 $< | awk '{for(i=1;i<=NF;i++)printf "%s,",$$i; print ""}' > $@

build/obj/%.o: src/%.c src/tango.h
	@mkdir -p $(dir $@)
	$(CC) $(CFLAGS) -c $< -o $@

build/tango: $(OBJ) $(TOULMIN_LIB)
	$(CC) $(CFLAGS) $(OBJ) $(TOULMIN_LIB) $(LDLIBS) -o $@

build/test_tango: tests/test_tango.c $(LIBOBJ) $(TOULMIN_LIB)
	$(CC) $(CFLAGS) -Isrc tests/test_tango.c $(LIBOBJ) $(TOULMIN_LIB) $(LDLIBS) -o $@

# The tests run in this folder: they read tests/testdata/ and ../go/pkg/custom/codes.yaml.
test: build/tango build/test_tango
	./build/tango gen tests/gen -t c -o build/generated.c
	$(CC) $(CFLAGS) -Ibuild tests/gen/run.c $(TOULMIN_LIB) $(LDLIBS) -o build/test_gen
	./build/test_gen
	@for file in tests/gen/*.invalid; do if ./build/tango gen "$$file" >/dev/null 2>build/gen.log; then echo "unexpected success: $$file"; exit 1; fi; done
	./build/test_tango

clean:
	rm -rf build
