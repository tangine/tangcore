NAME    := tangdown
VERSION := 0.10.0

CC      ?= cc

# The local tangine/c port (the same local-path dependency as tangstd/c).
TANGINE     ?= ../../tangine/c
TANGINE_LIB := $(TANGINE)/libtangine.a

CFLAGS  ?= -std=c11 -O2 -Wall -Wextra -Werror
CFLAGS  += -I$(TANGINE)/include
LDLIBS  := -lm

SRC    := $(wildcard src/*.c)
OBJ    := $(patsubst src/%.c,build/obj/%.o,$(SRC))
LIBOBJ := $(filter-out build/obj/main.o,$(OBJ))

.PHONY: build test clean

build: build/tangdown

$(TANGINE_LIB):
	$(MAKE) -C $(TANGINE) build

build/obj/gen.o: build/runtime.inc

build/runtime.inc: src/runtime.h
	@mkdir -p build
	od -An -v -tu1 $< | awk '{for(i=1;i<=NF;i++)printf "%s,",$$i; print ""}' > $@

build/obj/%.o: src/%.c src/tangdown.h
	@mkdir -p $(dir $@)
	$(CC) $(CFLAGS) -c $< -o $@

build/tangdown: $(OBJ) $(TANGINE_LIB)
	$(CC) $(CFLAGS) $(OBJ) $(TANGINE_LIB) $(LDLIBS) -o $@

build/test_tangdown: tests/test_tangdown.c $(LIBOBJ) $(TANGINE_LIB)
	$(CC) $(CFLAGS) -Isrc tests/test_tangdown.c $(LIBOBJ) $(TANGINE_LIB) $(LDLIBS) -o $@

# The tests run in this folder: they read tests/testdata/ and ../go/pkg/custom/codes.yaml.
test: build/tangdown build/test_tangdown
	./build/tangdown gen tests/gen -t c -o build/generated.c
	$(CC) $(CFLAGS) -Ibuild tests/gen/run.c $(TANGINE_LIB) $(LDLIBS) -o build/test_gen
	./build/test_gen
	@for file in tests/gen/*.invalid; do if ./build/tangdown gen "$$file" >/dev/null 2>build/gen.log; then echo "unexpected success: $$file"; exit 1; fi; done
	./build/test_tangdown

clean:
	rm -rf build
