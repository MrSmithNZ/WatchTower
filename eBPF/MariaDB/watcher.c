#include <stdio.h>
#include <stdlib.h>
#include <stdbool.h>
#include <errno.h>
#include <signal.h>
#include <unistd.h>
#include <bpf/libbpf.h>

#define EVENT_PROCESS    1
#define EVENT_DATA_SPIKE 2

struct event {
    __u64 bytes;
    __u32 type;
    __u32 pid;
    __u32 uid;
    char comm[16];
    char payload[128];
};


static volatile bool exiting = false;

static void sig_handler(int sig) {
    exiting = true;
}

static int handle_event(void *ctx, void *data, size_t data_sz) {
    const struct event *e = data;
    if (e->type == EVENT_PROCESS) {
        printf("[ALERT - CLI EXPORT] Binary: %s | PID: %u | UID: %u\n",
               e->payload, e->pid, e->uid);
    } else if (e->type == EVENT_DATA_SPIKE) {
        double kb = (double)e->bytes / 1024.0;
        printf("[ALERT - BULK EXPORT] %s (%s) sent %.1f KB in <1s | PID: %u\n",
               e->comm, e->payload, kb, e->pid);
    }
    return 0;
}

int main(void) {
    struct bpf_object *obj = NULL;
    struct bpf_program *prog = NULL;
    struct bpf_link *links[3] = {NULL, NULL, NULL};
    struct ring_buffer *rb = NULL;
    int map_fd, err, active_probes = 0;

    signal(SIGINT, sig_handler);
    signal(SIGTERM, sig_handler);

    obj = bpf_object__open_file("watcher.bpf.o", NULL);
    if (!obj) {
        fprintf(stderr, "Failed to open watcher.bpf.o\n");
        return 1;
    }

    err = bpf_object__load(obj);
    if (err) {
        fprintf(stderr, "Failed to load BPF object: %d\n", err);
        goto cleanup;
    }

    // Auto-attach all SEC() programs defined in watcher.bpf.c gracefully
    const char *prog_names[3] = {"handle_exec", "handle_tcp_send", "handle_unix_send"};
    for (int i = 0; i < 3; i++) {
        prog = bpf_object__find_program_by_name(obj, prog_names[i]);
        if (prog) {
            links[i] = bpf_program__attach(prog);
            if (links[i]) {
                active_probes++;
            } else {
                fprintf(stderr, "Warning: could not attach %s (skipping)\n", prog_names[i]);
            }
        }
    }

    if (active_probes == 0) {
        fprintf(stderr, "No eBPF probes could be attached. Exiting.\n");
        goto cleanup;
    }

    map_fd = bpf_object__find_map_fd_by_name(obj, "events");
    rb = ring_buffer__new(map_fd, handle_event, NULL, NULL);
    if (!rb) {
        fprintf(stderr, "Failed to create ring buffer\n");
        goto cleanup;
    }

    printf("Generic DB Watcher running (%d/3 probes active). Press Ctrl+C to stop...\n", active_probes);
    while (!exiting) {
        err = ring_buffer__poll(rb, 250);
        if (err == -EINTR) break;
    }

cleanup:
    ring_buffer__free(rb);
    for (int i = 0; i < 3; i++) {
        if (links[i]) bpf_link__destroy(links[i]);
    }
    bpf_object__close(obj);
    return 0;
}
