package diskspace

import (
	"fmt"
	"time"
)

// DuplicateLeaseError refuses a disk request from a session that already
// holds, or waits for, a disk lease on the same build target: queuing the same build
// twice only doubles the wait and the reservation.
type DuplicateLeaseError struct {
	Existing LeaseInfo
	// Waiting means the existing request is still queued.
	Waiting bool
	// For is how long it has waited or run.
	For time.Duration
}

func (e *DuplicateLeaseError) Error() string {
	state := "running"
	if e.Waiting {
		state = "waiting"
	}
	return fmt.Sprintf("this session already has a lease %s for %s: pid %d, label %q, %s %s", state,
		CleanLabel(e.Existing.Target), e.Existing.PID, CleanLabel(e.Existing.Label), state,
		e.For.Round(time.Second))
}

// checkDuplicate finds a live disk lease or disk waiter with the request's
// session and target. Only disk requests are checked: CPU-only leases are
// how parallel steps of one session (lint and test, say) share the
// machine, so they never count either way. A request without session and
// target, or one allowed to duplicate, is never refused; nor are files that
// predate the fields, which carry neither.
func checkDuplicate(req AdmitRequest, live, waiters []LeaseInfo) error {
	if req.AllowDuplicate || req.NeedBytes <= 0 || req.Session == "" || req.Target == "" {
		return nil
	}
	same := func(info LeaseInfo) bool {
		return info.NeedBytes > 0 && info.Session == req.Session && info.Target == req.Target
	}
	for _, info := range live {
		if same(info) {
			return &DuplicateLeaseError{Existing: info, For: max(req.Now.Sub(info.Started), 0)}
		}
	}
	for _, info := range waiters {
		if same(info) {
			return &DuplicateLeaseError{Existing: info, Waiting: true, For: max(req.Now.Sub(info.Started), 0)}
		}
	}
	return nil
}

// queueSelf is the request's place in the queue: its ticket's, or where it
// would be queued now.
func queueSelf(req AdmitRequest, waiters []LeaseInfo) LeaseInfo {
	if req.Ticket != nil {
		return req.Ticket.info
	}
	var lastSeq int64
	for _, w := range waiters {
		lastSeq = max(lastSeq, w.Seq)
	}
	agingSec := int64(-1)
	if req.AgingInterval > 0 {
		agingSec = max(int64(req.AgingInterval/time.Second), 1)
	}
	return LeaseInfo{PID: req.PID, Label: req.Label, NeedBytes: max(req.NeedBytes, 0), CPUs: req.CPUs,
		Seq: lastSeq + 1, Priority: cpuPriority(req), Started: req.Now.UTC(), MemBytes: max(req.MemBytes, 0),
		Session: req.Session, Target: req.Target, AgingSec: agingSec}
}

// queueView decides which waiters stand in the disk queue and which in the
// CPU queue. A waiter with both needs stands in a queue only while the
// other resource does not hold it, so it never passes a block on one
// resource on to the waiters of the other: a CPU-only request does not
// wait behind it while a disk waiter holds it, nor a disk-only request
// while CPU slots hold it. The check looks one level deep, so it cannot
// cycle.
type queueView struct {
	waiters      []LeaseInfo
	req          AdmitRequest
	reservedCPUs int
}

// sameTicket tells a waiter's own ticket apart; a Seq alone may repeat
// across the two ticket suffixes when an older client numbers its tickets.
func sameTicket(a, b LeaseInfo) bool { return a.Seq == b.Seq && a.PID == b.PID }

func (q queueView) before(a, b LeaseInfo) bool {
	return grantedBefore(a, b, q.req.Now, q.req.AgingInterval)
}

// countAhead counts the waiters other than self in queue that are granted
// before self.
func (q queueView) countAhead(self LeaseInfo, queue func(LeaseInfo) bool) int {
	n := 0
	for _, w := range q.waiters {
		if !sameTicket(w, self) && queue(w) && q.before(w, self) {
			n++
		}
	}
	return n
}

// inDiskQueue: w needs disk that can fit at all, and if it asks for CPU
// too, the CPU slots and the CPU queue do not hold it.
func (q queueView) inDiskQueue(w LeaseInfo) bool {
	if !diskWaiterCounts(w, q.req) {
		return false
	}
	if w.CPUs <= 0 {
		return true
	}
	if q.req.CPUSlots > 0 && q.reservedCPUs+w.CPUs > q.req.CPUSlots {
		return false
	}
	for _, v := range q.waiters {
		if !sameTicket(v, w) && v.CPUs > 0 && q.before(v, w) {
			return false
		}
	}
	return true
}

// inCPUQueue: w asks for CPU, and if it needs disk too, no disk waiter
// granted before it holds it.
func (q queueView) inCPUQueue(w LeaseInfo) bool {
	if w.CPUs <= 0 {
		return false
	}
	if w.NeedBytes <= 0 {
		return true
	}
	for _, v := range q.waiters {
		if !sameTicket(v, w) && diskWaiterCounts(v, q.req) && q.before(v, w) {
			return false
		}
	}
	return true
}

// diskWaiterCounts reports whether w holds the disk queue: it needs disk,
// and its need fits the file system above the floor at all. A need that can
// never fit would otherwise block every later disk waiter until its own
// --wait ran out; the CLI refuses such a request up front, so this only
// guards against tickets from older or foreign clients.
func diskWaiterCounts(w LeaseInfo, req AdmitRequest) bool {
	if w.NeedBytes <= 0 {
		return false
	}
	return req.CapacityBytes <= 0 || satAdd(w.NeedBytes, max(req.FloorBytes, 0)) <= req.CapacityBytes
}

// NeverFits reports why a disk need can never be admitted on a file system
// of capacity bytes with the floor kept free, or "" when it can or the
// capacity is unknown.
func NeverFits(need, floor, capacity int64) string {
	if need <= 0 || capacity <= 0 || satAdd(need, max(floor, 0)) <= capacity {
		return ""
	}
	return fmt.Sprintf("%s GiB needed plus the %s GiB floor exceeds the file system's %s GiB",
		GiBString(need), GiBString(max(floor, 0)), GiBString(capacity))
}
