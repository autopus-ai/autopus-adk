package cli

// Verify-mode check (scratch clone only): a young Go backport outside the kept versions.

import (
	"fmt"
	"testing"
	"time"
)

func TestVerify3_GoYoungBackportPinBlocks(t *testing.T) {
	kv := map[string]string{"/example.com/m/@latest": fmt.Sprintf(`{"Version":"v1.15.0","Time":%q}`, rvAgo(50*rvDay))}
	list := ""
	for i := 0; i <= 15; i++ {
		v := fmt.Sprintf("v1.%d.0", i)
		list += v + "\n"
		kv["/example.com/m/@v/"+v+".info"] = fmt.Sprintf(`{"Time":%q}`, rvAgo(time.Duration(200-10*i)*rvDay))
	}
	list += "v1.2.1\n"
	kv["/example.com/m/@v/v1.2.1.info"] = fmt.Sprintf(`{"Time":%q}`, rvAgo(rvDay))
	kv["/example.com/m/@v/list"] = list
	rvSet(t, kv)
	useFixtureRegistry(t, 0)
	gomod := "module example.com/x\n\ngo 1.27\n\nrequire example.com/m v1.2.1\n"
	got := runStopReply(t, newManifestRepo(t, nil, map[string]string{"go.mod": gomod}), freshSession(t), "done")
	t.Logf("pin v1.2.1 (1 day old backport): decision=%q reason=%q", got.Decision, got.Reason)
	if got.Decision != "block" {
		t.Errorf("young backport pin not blocked")
	}
}
