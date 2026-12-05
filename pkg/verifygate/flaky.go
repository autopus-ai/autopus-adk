package verifygate

// FlakyTest is a test that both failed and passed when the same HEAD
// snapshot ran it several times (headCount): flaky on that commit, whatever
// the change under work did. It is reported, never skipped.
type FlakyTest struct {
	Test   string `json:"test"`
	Failed int    `json:"failed"`
	Passed int    `json:"passed"`
	// FailedSeconds is the longest failed run's elapsed time on HEAD.
	FailedSeconds float64 `json:"failed_seconds,omitempty"`
}

// flaky are the top-level tests of keys whose runs in this HEAD run mixed
// failures and passes. Answers taken from the cache (decided) were seen at
// an earlier stop, so they are not a new sighting.
func (h headResult) flaky(keys []string) []FlakyTest {
	var out []FlakyTest
	for _, key := range keys {
		if pkg, top, ok := splitTestKey(key); !ok || key != pkg+"."+top || h.decided[key] {
			continue
		}
		f := FlakyTest{Test: key}
		for _, r := range h.runs[key] {
			if r.Failed {
				f.Failed++
				f.FailedSeconds = max(f.FailedSeconds, r.Seconds)
			} else {
				f.Passed++
			}
		}
		if f.Failed > 0 && f.Passed > 0 {
			out = append(out, f)
		}
	}
	return out
}
