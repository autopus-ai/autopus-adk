package cli

// diskLeaseLong is the long help of `auto disk lease`.
const diskLeaseLong = "Runs a heavy command only while free space minus the reservations of other running leases, minus " +
	"its own need, stays at or above disk.min_free_gb, and while fewer than disk.lease.max_concurrent leases run when " +
	"that is above 0. Otherwise it reclaims once (disk.lease.reclaim_on_shortage) and waits, polling every 5 seconds, " +
	"up to --wait (default disk.lease.wait_minutes). Disk waiters queue first in, first out: a waiter is admitted only " +
	"when no disk waiter queued before it is still waiting, so whoever polls first after space frees does not jump the " +
	"queue, and a dead waiter leaves the queue at once. A request with --cpu too stands in both queues, but only in " +
	"the queue whose resource it is waiting for, so it never holds CPU-only or disk-only requests behind a block on " +
	"the other resource. A --need larger than the file system minus the floor is " +
	"refused at once; any other head waiter holds the queue for at most its own --wait. The waiter prints its " +
	"position when it changes.\n\n" +
	"A second disk lease (--need or --for) from the same agent session (CLAUDE_CODE_SESSION_ID, else " +
	"CODEX_THREAD_ID) for the same build " +
	"target (CARGO_TARGET_DIR, relative to the working directory, else the absolute --dir or working directory), " +
	"while the first disk lease still runs or waits, is refused at once with exit 4 and names the first; wait for it " +
	"to finish. CPU-only leases are never checked or counted, a lease requested inside a leased command is never a " +
	"duplicate, and AUTOPUS_LEASE_ALLOW_DUPLICATE=1 skips the check. Without a session variable there is no check. " +
	"Claude Code subagents share their parent's CLAUDE_CODE_SESSION_ID, so two subagents of one session leasing disk " +
	"for the same target are duplicates.\n\n" +
	"--cpu N also reserves N of the machine's CPU slots (disk.lease.cpu_slots or AUTOPUS_LEASE_CPU_SLOTS, default the " +
	"logical CPU count; a larger N is clamped to it). CPU waiters are admitted by --priority class (interactive, ci, " +
	"background; in GitHub Actions the default follows GITHUB_EVENT_NAME), first in, first out within a class, and a " +
	"waiter rises one class every disk.lease.aging_minutes (default 10) so none starves; running holders are never " +
	"preempted. The head waiter also waits while the 1-minute load average, counting grants it does not show yet, is " +
	"above disk.lease.max_load_ratio (default 0.85) × logical CPUs, while available memory minus the --mem " +
	"reservations of running leases is below --mem plus disk.lease.min_free_mem_gb (default 8, capped at an eighth of total memory when unset), and on macOS while " +
	"memory pressure is critical; AUTOPUS_LEASE_MAX_LOAD_RATIO and AUTOPUS_LEASE_MIN_FREE_MEM_GB override the keys. " +
	"When no lease runs and load alone has held the head waiter for disk.lease.max_load_wait_minutes (default 10), " +
	"it starts anyway, one at a time. The command runs " +
	"with AUTOPUS_LEASE_CPUS=N and GOMAXPROCS=N unless GOMAXPROCS is already set. --cpu alone needs no --need. " +
	"Leases live in the current user's state dir, or in the shared dir AUTOPUS_LEASE_DIR or disk.lease.dir names.\n\n" +
	"The reservation is held for the whole run and released when the command exits, or when this process dies.\n\n" +
	"Exit status: the command's own status, 128+N when signal N ended it, 3 when the wait ran out, 4 when a " +
	"duplicate disk lease was refused, 127 when the command could not start, 1 a usage, configuration, or " +
	"measurement failure."
