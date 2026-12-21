
CC ?= gcc
CLANG ?= clang

# Automatically map CPU architecture to eBPF target macro (x86_64 -> x86, armv7l -> arm, aarch64 -> arm64)
UNAME_M := $(shell uname -m)
ifeq ($(UNAME_M),x86_64)
	BPF_ARCH := x86
else ifeq ($(UNAME_M),armv7l)
	BPF_ARCH := arm
else ifeq ($(UNAME_M),aarch64)
	BPF_ARCH := arm64
else
	BPF_ARCH := $(UNAME_M)
endif

# Automatically detect Debian/Ubuntu/Raspbian multiarch include path
MULTIARCH := $(shell $(CC) -print-multiarch 2>/dev/null)
BPF_INCLUDES := $(if $(MULTIARCH),-I/usr/include/$(MULTIARCH),)

BPF_CFLAGS := -O2 -g -target bpf -D__TARGET_ARCH_$(BPF_ARCH) $(BPF_INCLUDES)
CFLAGS := -O2 -Wall
LDFLAGS := -lbpf

TARGET := watcher
BPF_OBJ := watcher.bpf.o

.PHONY: all clean run install

all: $(TARGET) $(BPF_OBJ)

$(BPF_OBJ): watcher.bpf.c
	$(CLANG) $(BPF_CFLAGS) -c $< -o $@

$(TARGET): watcher.c
	$(CC) $(CFLAGS) $< $(LDFLAGS) -o $@

run: all
	sudo ./$(TARGET)

clean:
	rm -f $(TARGET) $(BPF_OBJ)
