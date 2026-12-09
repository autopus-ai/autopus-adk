package cli

import (
	"context"
	"fmt"
	"math"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/insajin/autopus-adk/pkg/diskspace"
)

// Seams of `auto disk lease`: the poll interval and the wait between polls.
var (
	diskLeasePoll  = 5 * time.Second
	diskLeaseSleep = func(ctx context.Context, d time.Duration) {
		select {
		case <-ctx.Done():
		case <-time.After(d):
		}
	}
)

// exitCodeLeaseNotStarted is the status of a command that could not start,
// the shell's "command not found" code.
const exitCodeLeaseNotStarted = 127

type diskLeaseOptions struct {
	flags    diskFlags
	need     string
	reserve  string
	cpu      int
	mem      string
	priority string
	wait     time.Duration
	label    string
}

// leaseRequest is what one lease asks for, resolved from flags and config.
type leaseRequest struct {
	need int64
	cpus int
	// priority and aging order the CPU queue (diskspace.RankWaiters).
	priority string
	aging    time.Duration
	slots    int
	mem      int64
	load     diskspace.LoadPolicy
	wait     time.Duration
	label    string
	// session and target identify the request for the duplicate rule;
	// capacity is the file system's size (0 unknown).
	session        string
	target         string
	allowDuplicate bool
	capacity       int64
}

func newDiskLeaseCmd() *cobra.Command {
	var opts diskLeaseOptions
	cmd := &cobra.Command{
		Use:           "lease (--need <GiB> | --for <reserve> | --cpu <N>) [--wait <duration>] [--label <text>] -- <command> [args...]",
		Short:         "Run a heavy command under a machine-wide disk and CPU reservation",
		Long:          diskLeaseLong,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runDiskLease(cmd, opts, args)
		},
	}
	cmd.Flags().StringVar(&opts.flags.dir, "dir", "", "Project directory (default: current directory)")
	cmd.Flags().StringVar(&opts.need, "need", "", "GiB the command needs, at least 1")
	cmd.Flags().StringVar(&opts.reserve, "for", "", "name of a disk.reserves entry in autopus.yaml")
	cmd.Flags().IntVar(&opts.cpu, "cpu", 0, "CPU slots the command reserves, at least 1")
	cmd.Flags().StringVar(&opts.mem, "mem", "", "memory the command reserves with --cpu, such as 8G (default none)")
	cmd.Flags().StringVar(&opts.priority, "priority", "", "CPU queue class: interactive, ci, or background "+
		"(default ci; in GitHub Actions from GITHUB_EVENT_NAME)")
	cmd.Flags().DurationVar(&opts.wait, "wait", -1, "how long to wait for space (default disk.lease.wait_minutes)")
	cmd.Flags().StringVar(&opts.label, "label", "", "what the lease is for, shown by `auto disk status`")
	return cmd
}

func runDiskLease(cmd *cobra.Command, opts diskLeaseOptions, args []string) error {
	usage := func(line string) error { return diskFail(cmd, false, 1, "", "disk lease: "+line, nil) }
	needSet, reserveSet, cpuSet := cmd.Flags().Changed("need"), cmd.Flags().Changed("for"), cmd.Flags().Changed("cpu")
	switch {
	case needSet && reserveSet, !needSet && !reserveSet && !cpuSet:
		return usage("give exactly one of --need <GiB> and --for <reserve>, or --cpu <N>")
	case cpuSet && (opts.cpu < 1 || opts.cpu > diskspace.MaxLeaseCPUs):
		return usage(fmt.Sprintf("--cpu must be a number of CPU slots from 1 to %d", diskspace.MaxLeaseCPUs))
	case cmd.Flags().Changed("priority") && !cpuSet:
		return usage("--priority orders the CPU queue; give it with --cpu <N>")
	case cmd.Flags().Changed("mem") && !cpuSet:
		return usage("--mem reserves memory in the CPU queue; give it with --cpu <N>")
	case cmd.Flags().Changed("wait") && opts.wait < 0:
		return usage("--wait must not be negative")
	case cmd.ArgsLenAtDash() != 0 || len(args) == 0:
		return usage("name the command after --, as in: auto disk lease --need 20 -- go test ./...")
	}
	// The default label is the program name only: the full argv may carry
	// tokens, and the label is stored and printed (security review L4).
	label := opts.label
	if label == "" {
		label = filepath.Base(args[0])
	}
	label = diskspace.CleanLabel(label)
	if cpuSet && !needSet && !reserveSet && !leaseCPUSupported {
		// No lease can be held here; a CPU lease is an optimisation, so the
		// command still runs, with the CPU environment it would have had.
		cpus := min(opts.cpu, leaseCPUSlots(config.DiskLeaseEffective{}))
		fmt.Fprintln(cmd.ErrOrStderr(), "disk lease: CPU leases are not supported on this system; running unleased")
		return leaseExit(runLeased(cmd, args, nil, leaseEnv(os.Environ(), cpus)))
	}
	dc, err := loadDiskContext(cmd, opts.flags, false, "lease")
	if err != nil {
		return err
	}
	req := leaseRequest{label: label, wait: opts.wait}
	if needSet {
		gib, err := strconv.ParseFloat(strings.TrimSpace(opts.need), 64)
		// Written as a negated range so NaN fails it too.
		if err != nil || !(gib >= 1 && gib <= diskspace.MaxLeaseGiB) {
			return usage(fmt.Sprintf("--need must be a number of GiB from 1 to %d", diskspace.MaxLeaseGiB))
		}
		req.need = int64(math.Ceil(gib * float64(diskspace.GiB)))
	} else if reserveSet {
		var ok bool
		if req.need, ok = dc.disk.ReserveBytes(opts.reserve); !ok {
			return usage(fmt.Sprintf("reserve %q is not configured under disk.reserves in autopus.yaml", opts.reserve))
		}
		if gb := dc.disk.Reserves[opts.reserve]; gb > diskspace.MaxLeaseGiB {
			return usage(fmt.Sprintf("reserve %q is above %d GiB", opts.reserve, diskspace.MaxLeaseGiB))
		}
	}
	if req.need > 0 {
		if why := diskspace.NeverFits(req.need, dc.disk.FloorBytes(), dc.space.TotalBytes); why != "" {
			return usage(why + ", so it could never start")
		}
	}
	req.capacity = dc.space.TotalBytes
	req.aging = time.Duration(dc.disk.Lease.AgingMinutes) * time.Minute
	// Slots are known to a disk-only request too, so it can tell a waiter
	// held by the CPU slots from one that holds the disk queue.
	req.slots = leaseCPUSlots(dc.disk.Lease)
	if err := leaseIdentity(os.Getenv, dc.projectDir, &req); err != nil {
		return diskFail(cmd, false, 1, "", "disk lease: "+err.Error(), nil)
	}
	if cpuSet {
		req.cpus = min(opts.cpu, req.slots)
		if err := resolveLeaseMachine(cmd, opts, dc, &req); err != nil {
			return err
		}
		if req.priority = defaultLeasePriority(os.Getenv); cmd.Flags().Changed("priority") {
			if req.priority, err = diskspace.ParsePriority(opts.priority); err != nil {
				return usage(err.Error())
			}
		}
	}
	dir, err := openLeaseDir(dc.disk.Lease)
	if err != nil {
		return diskFail(cmd, false, 1, "", "disk lease: "+err.Error(), nil)
	}
	if req.wait < 0 {
		req.wait = time.Duration(dc.disk.Lease.WaitMinutes) * time.Minute
	}
	lease, err := waitForLease(cmd, dc, dir, req)
	if lease == nil {
		return err
	}
	defer lease.Release()
	env := append(os.Environ(), envLeaseParentPID+"="+strconv.Itoa(os.Getpid()))
	if req.cpus > 0 {
		env = leaseEnv(env, req.cpus)
	}
	return leaseExit(runLeased(cmd, args, lease, env))
}

// waitForLease admits the request, reclaiming once on the first disk
// shortage when configured, and polls until the wait ends
// (REQ-DISK2-LEASE-02). A refused request keeps its queue ticket across
// polls, and a disk waiter is told its place in the disk queue.
func waitForLease(cmd *cobra.Command, dc diskContext, dir diskspace.LeaseDir, req leaseRequest) (*diskspace.Lease, error) {
	ctx := cmd.Context()
	start := diskNow()
	reclaimed := !dc.disk.Lease.ReclaimOnShortage
	var ticket *diskspace.Ticket
	defer func() { ticket.Release() }()
	lastPos := -1
	for {
		admission, err := diskspace.AdmitIn(ctx, dir, diskspace.AdmitRequest{
			Free:       func() (int64, error) { space, err := diskFree(dc.projectDir); return space.AvailBytes, err },
			FloorBytes: dc.disk.FloorBytes(), NeedBytes: req.need, MaxConcurrent: dc.disk.Lease.MaxConcurrent,
			CPUs: req.cpus, CPUSlots: req.slots, Ticket: ticket, Priority: req.priority, AgingInterval: req.aging,
			MemBytes: req.mem, Load: req.load, Label: req.label, PID: os.Getpid(), Now: diskNow(),
			Session: req.session, Target: req.target, AllowDuplicate: req.allowDuplicate,
			CapacityBytes: req.capacity})
		if dup := leaseDuplicateFailure(cmd, err); dup != nil {
			return nil, dup
		}
		if err != nil {
			return nil, diskFail(cmd, false, 1, "", "disk lease: "+err.Error(), nil)
		}
		if admission.Ticket != nil {
			ticket = admission.Ticket
		}
		if req.need > 0 {
			recordDiskSample(diskspace.Space{AvailBytes: admission.FreeBytes, Mount: dc.space.Mount})
		}
		if admission.Admitted() {
			ticket = nil // consumed by the admission
			if admission.Forced {
				reportForcedAdmission(cmd, req, admission)
			}
			return admission.Lease, nil
		}
		if !reclaimed && admission.DiskShort {
			reclaimed = true
			freed := leaseShortageReclaim(ctx, dc)
			recordDiskEvent(diskspace.Event{Kind: diskspace.EventLeaseReclaimed, FreeBytes: admission.FreeBytes,
				ReclaimedBytes: freed, Message: req.label})
			continue
		}
		waited := diskNow().Sub(start)
		if waited >= req.wait {
			return nil, leaseRefused(cmd, dc, req, admission, waited)
		}
		reportDiskQueue(cmd, req, admission, &lastPos)
		poll := diskLeasePoll
		if req.cpus > 0 {
			poll = min(poll, leasePollInterval())
		}
		diskLeaseSleep(ctx, min(poll, req.wait-waited))
	}
}

// leaseRefused reports the budget that kept the lease from starting.
func leaseRefused(cmd *cobra.Command, dc diskContext, req leaseRequest, a diskspace.Admission, waited time.Duration) error {
	line := fmt.Sprintf("disk lease: %s GiB needed above the floor, %s GiB available after %s GiB reserved by %d leases%s; waited %s",
		diskspace.GiBString(req.need), diskspace.GiBString(a.AvailableBytes), diskspace.GiBString(a.ReservedBytes),
		len(a.Live), diskAheadText(a.DiskWaiting), waited.Round(time.Second))
	switch {
	case a.CountLimited:
		line = fmt.Sprintf("disk lease: %d leases already run (disk.lease.max_concurrent=%d); waited %s",
			len(a.Live), dc.disk.Lease.MaxConcurrent, waited.Round(time.Second))
	case !a.DiskShort && a.DiskWaiting == 0 && req.cpus > 0:
		line = cpuRefusalLine(req.cpus, req.slots, a, waited)
	}
	recordDiskEvent(diskspace.Event{Kind: diskspace.EventLeaseRefused, FreeBytes: a.FreeBytes, Message: req.label})
	return diskFail(cmd, false, exitCodeDiskInsufficient, "", line, nil)
}

// leaseShortageReclaim runs the trim and reclaim applies once and returns
// the bytes they freed. Their own output is not printed: the lease's
// stdout belongs to the command it wraps. Nobody watches this reclaim, so
// it removes only what the automatic reclaim may: released worktrees,
// resumable session scratchpads, and large files stay for a person.
func leaseShortageReclaim(ctx context.Context, dc diskContext) int64 {
	var freed int64
	if s := surveyTrim(ctx, dc, ""); !s.plan.Inactive && s.refused() == nil {
		result := diskspace.Apply(s.plan, diskspace.ApplyOptions{Cache: s.cacheRoot, WorkDir: s.workRoot, UID: s.uid})
		freed += result.Total.DeletedBytes
		recordDiskEvent(diskspace.Event{Kind: diskspace.EventTrimApply, FreeBytes: dc.space.AvailBytes,
			ReclaimedBytes: result.Total.DeletedBytes, Count: result.Total.Deleted})
	}
	result := planReclaim(ctx, dc).automatic().apply(ctx)
	recordDiskEvent(diskspace.Event{Kind: diskspace.EventReclaimApply, FreeBytes: dc.space.AvailBytes,
		ReclaimedBytes: result.DeletedBytes, Count: result.Worktrees + result.Scratchpads + result.Regenerable})
	return freed + result.DeletedBytes
}

// runLeased runs argv with the inherited streams and env, and returns its
// exit code (REQ-DISK2-LEASE-03), holding the lease when there is one.
// SIGTERM and SIGHUP sent to this process are forwarded. SIGINT is caught
// but not forwarded: a terminal delivers it to the whole foreground process
// group, the command included, and a second copy would read as a forced
// abort to tools such as cargo.
func runLeased(cmd *cobra.Command, argv []string, lease *diskspace.Lease, env []string) int {
	child := exec.Command(argv[0], argv[1:]...)
	child.Stdin, child.Stdout, child.Stderr = cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr()
	child.Env = env
	// The command holds the lease's open file description too (as fd 3), so
	// the flock, and with it the reservation, outlives a killed wrapper for
	// as long as the command runs (REQ-DISK2-LEASE-03).
	if lease != nil {
		child.ExtraFiles = []*os.File{lease.File()}
	}
	signals := make(chan os.Signal, 4)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(signals)
	if err := child.Start(); err != nil {
		fmt.Fprintln(cmd.ErrOrStderr(), terminalSafe(fmt.Sprintf("disk lease: cannot start %s: %v", argv[0], err)))
		return exitCodeLeaseNotStarted
	}
	done := make(chan struct{})
	go func() {
		for {
			select {
			case sig := <-signals:
				if sig != syscall.SIGINT {
					_ = child.Process.Signal(sig)
				}
			case <-done:
				return
			}
		}
	}()
	err := child.Wait()
	close(done)
	return childExitCode(child, err)
}

func leaseExit(code int) error {
	if code == 0 {
		return nil
	}
	return &diskExit{code: code}
}
