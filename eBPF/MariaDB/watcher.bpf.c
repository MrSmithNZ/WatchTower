#include <linux/bpf.h>
#include <linux/ptrace.h>
#include <bpf/bpf_helpers.h>

char LICENSE[] SEC("license") = "Dual MIT/GPL";

#define EVENT_PROCESS    1
#define EVENT_DATA_SPIKE 2

// 100 KB threshold: ignores phpMyAdmin login (~20 KB), catches real exports
#define SPIKE_THRESHOLD_BYTES (100 * 1024)
#define WINDOW_NS 1000000000ULL

// Put __u64 first so struct alignment is identical on 32-bit ARM and 64-bit x86
struct event {
    __u64 bytes;
    __u32 type;
    __u32 pid;
    __u32 uid;
    char comm[16];
    char payload[128];
};

struct traffic_stats {
    __u64 window_start_ns;
    __u64 bytes_sent;
    __u32 alerted;
};

struct {
    __uint(type, BPF_MAP_TYPE_RINGBUF);
    __uint(max_entries, 1 << 20);
} events SEC(".maps");

struct {
    __uint(type, BPF_MAP_TYPE_HASH);
    __uint(max_entries, 64);
    __type(key, __u32);
    __type(value, struct traffic_stats);
} db_traffic SEC(".maps");

struct trace_event_raw_sched_process_exec {
    unsigned short common_type;
    unsigned char common_flags;
    unsigned char common_preempt_count;
    int common_pid;
    __u32 __data_loc_filename;
    __s32 pid;
    __s32 old_pid;
};

static __always_inline int str_eq(const char *a, const char *b, int n) {
    #pragma unroll
    for (int i = 0; i < n; i++) {
        if (a[i] != b[i]) return 0;
    }
    return 1;
}

static __always_inline int is_export_tool(const char *path) {
    int len = 0;
    #pragma unroll
    for (int i = 0; i < 128; i++) {
        if (path[i] == '\0') break;
        len++;
    }
    if (len >= 12 && str_eq(path + (len - 12), "mariadb-dump", 12)) return 1;
    if (len >= 9) {
        const char *tail9 = path + (len - 9);
        if (str_eq(tail9, "mysqldump", 9)) return 1;
        if (str_eq(tail9, "mysqlpump", 9)) return 1;
    }
    if (len >= 8 && str_eq(path + (len - 8), "mydumper", 8)) return 1;
    return 0;
}

static __always_inline int is_db_daemon(const char *comm) {
    if (str_eq(comm, "mariadbd", 8)) return 1;
    if (str_eq(comm, "mysqld", 6)) return 1;
    return 0;
}

SEC("tracepoint/sched/sched_process_exec")
int handle_exec(struct trace_event_raw_sched_process_exec *ctx) {
    char fname[128] = {};
    unsigned short fname_off = ctx->__data_loc_filename & 0xFFFF;
    bpf_probe_read_kernel_str(&fname, sizeof(fname), (void *)ctx + fname_off);

    if (!is_export_tool(fname)) {
        return 0;
    }

    struct event *e = bpf_ringbuf_reserve(&events, sizeof(*e), 0);
    if (!e) return 0;

    e->bytes = 0;
    e->type = EVENT_PROCESS;
    e->pid = bpf_get_current_pid_tgid() >> 32;
    e->uid = (__u32)bpf_get_current_uid_gid();
    bpf_get_current_comm(&e->comm, sizeof(e->comm));
    __builtin_memcpy(&e->payload, fname, sizeof(e->payload));

    bpf_ringbuf_submit(e, 0);
    return 0;
}

static __always_inline int record_db_send_ret(struct pt_regs *ctx, const char *proto) {
    char comm[16] = {};
    bpf_get_current_comm(&comm, sizeof(comm));

    if (!is_db_daemon(comm)) {
        return 0;
    }

    // Read the exact return value (bytes actually sent) from the return register
		   long ret = 0;
		#if defined(__TARGET_ARCH_x86)
			ret = (long)ctx->rax;
		#elif defined(__TARGET_ARCH_arm)
			ret = (long)ctx->uregs[0];
		#endif
    // Ignore errors (ret <= 0) or absurd values
    if (ret <= 0 || ret > 100000000) return 0;

    __u32 pid = bpf_get_current_pid_tgid() >> 32;
    __u64 now = bpf_ktime_get_ns();

    struct traffic_stats *stats = bpf_map_lookup_elem(&db_traffic, &pid);
    if (!stats) {
        struct traffic_stats new_stats = {
            .window_start_ns = now,
            .bytes_sent = (__u64)ret,
            .alerted = 0,
        };
        bpf_map_update_elem(&db_traffic, &pid, &new_stats, BPF_ANY);
        return 0;
    }

    if (now - stats->window_start_ns > WINDOW_NS) {
        stats->window_start_ns = now;
        stats->bytes_sent = (__u64)ret;
        stats->alerted = 0;
    } else {
        stats->bytes_sent += (__u64)ret;
    }

    if (stats->bytes_sent >= SPIKE_THRESHOLD_BYTES && !stats->alerted) {
        stats->alerted = 1;

        struct event *e = bpf_ringbuf_reserve(&events, sizeof(*e), 0);
        if (e) {
            e->bytes = stats->bytes_sent;
            e->type = EVENT_DATA_SPIKE;
            e->pid = pid;
            e->uid = (__u32)bpf_get_current_uid_gid();
            __builtin_memcpy(&e->comm, comm, sizeof(e->comm));
            __builtin_memcpy(&e->payload, proto, 16);
            bpf_ringbuf_submit(e, 0);
        }
    }
    return 0;
}

// Use kretprobe to capture the exact return value (number of bytes sent)
SEC("kretprobe/tcp_sendmsg")
int handle_tcp_send(struct pt_regs *ctx) {
    return record_db_send_ret(ctx, "TCP Socket");
}

SEC("kretprobe/unix_stream_sendmsg")
int handle_unix_send(struct pt_regs *ctx) {
    return record_db_send_ret(ctx, "Unix Socket");
}
