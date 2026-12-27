package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
)

const historyList = "TestA\nTestB\nTestC\nTestD\nTestE\nTestF\nTestG\nTestH\n"
const sampleEvents = `{"Action":"pass","Package":"shop","Test":"TestA","Elapsed":8}
{"Action":"pass","Package":"shop","Test":"TestC","Elapsed":7}
{"Action":"pass","Package":"shop","Test":"TestE","Elapsed":6}
{"Action":"pass","Package":"shop","Test":"TestG","Elapsed":5}
{"Action":"pass","Package":"shop","Test":"TestB","Elapsed":1}
{"Action":"pass","Package":"shop","Test":"TestD","Elapsed":1}
{"Action":"pass","Package":"shop","Test":"TestF","Elapsed":1}
{"Action":"pass","Package":"shop","Test":"TestH","Elapsed":1}
{"Action":"pass","Package":"shop","Test":"TestH/sub","Elapsed":50}
{"Action":"pass","Package":"other","Test":"TestA","Elapsed":77}
{"Action":"pass","Package":"shop","Elapsed":30}
`

func writeEvents(t *testing.T, body string) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "durations.jsonl")
	if err := os.WriteFile(file, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestHistoryPlanMatchesComparisonAndPreservesEveryTest(t *testing.T) {
	input := writeEvents(t, sampleEvents)
	args := []string{"-package", "shop", "-total", "2", "-timings", input}
	output, stderr, code := runTool(t, historyList, append([]string{"compare"}, args...)...)
	if code != 0 {
		t.Fatalf("comparison failed: %s", stderr)
	}
	var answer struct {
		Hash, Balanced struct {
			Max    float64 `json:"max_seconds"`
			Shards []struct {
				Tests   []string `json:"tests"`
				Seconds float64  `json:"seconds"`
			} `json:"shards"`
		}
	}
	if err := json.Unmarshal([]byte(output), &answer); err != nil {
		t.Fatal(err)
	}
	if answer.Hash.Max != 26 || answer.Balanced.Max != 15 {
		t.Fatalf("expected 26s hash and 15s balanced longest estimated times: %s", output)
	}
	var union []string
	var manifests []string
	dir := t.TempDir()
	for i := 0; i < 2; i++ {
		manifestPath := filepath.Join(dir, fmt.Sprint(i))
		opt := []string{"plan", "-index", fmt.Sprint(i), "-manifest", manifestPath}
		expr, stderr, code := runTool(t, historyList, append(opt, args...)...)
		if code != 0 {
			t.Fatalf("plan failed: %s", stderr)
		}
		re := regexp.MustCompile(strings.TrimSpace(expr))
		var owned []string
		for _, n := range strings.Fields(historyList) {
			if re.MatchString(n) {
				owned = append(owned, n)
			}
		}
		if !reflect.DeepEqual(owned, answer.Balanced.Shards[i].Tests) || answer.Balanced.Shards[i].Seconds != 15 {
			t.Fatalf("shard %d selected %v: %s", i, owned, output)
		}
		union = append(union, owned...)
		manifests = append(manifests, manifestPath)
	}
	sort.Strings(union)
	if !reflect.DeepEqual(union, strings.Fields(historyList)) {
		t.Fatalf("not exactly one owner: %v", union)
	}
	if _, stderr, code := runTool(t, "", "verify", manifests[0], manifests[1]); code != 0 {
		t.Fatal(stderr)
	}
	if _, stderr, code := runTool(t, historyList, "plan", "-total", "2", "-index", "0", "-manifest", manifests[0]); code != 0 {
		t.Fatal(stderr)
	}
	if _, stderr, code := runTool(t, "", "verify", manifests[0], manifests[1]); code == 0 || !strings.Contains(stderr, "different plan") {
		t.Fatalf("mixed equal-sized plans were accepted: %s", stderr)
	}
}

func TestHistoryFallsBackWhenEvidenceCannotBeUsed(t *testing.T) {
	args := []string{"plan", "-total", "2", "-index", "1"}
	baseline, stderr, code := runTool(t, historyList, args...)
	if code != 0 {
		t.Fatal(stderr)
	}
	for _, body := range []string{"", "not-json", strings.ReplaceAll(sampleEvents, "shop", "unknown"), sampleEvents + `{"Action":"fail","Package":"shop"}`, strings.Split(sampleEvents, "\n")[0]} {
		expr, stderr, code := runTool(t, historyList, append(args, "-package", "shop", "-timings", writeEvents(t, body))...)
		if code != 0 || expr != baseline || !strings.Contains(stderr, "fallback") {
			t.Errorf("bad history must fall back to hash: %s %s", expr, stderr)
		}
	}
	input := writeEvents(t, sampleEvents)
	for _, extra := range []string{"", "TestNew\n"} {
		var joined []string
		for i := 0; i < 2; i++ {
			expr, stderr, code := runTool(t, historyList+extra, "plan", "-total", "2", "-index", fmt.Sprint(i), "-skip", "^Test[ACE]$", "-timings", input, "-package", "shop")
			if code != 0 || strings.Contains(stderr, "fallback") {
				t.Fatalf("skip-aware plan: %s", stderr)
			}
			re := regexp.MustCompile(strings.TrimSpace(expr))
			for _, n := range strings.Fields(historyList + extra) {
				if re.MatchString(n) {
					joined = append(joined, n)
				}
			}
		}
		sort.Strings(joined)
		if !reflect.DeepEqual(joined, strings.Fields(historyList+extra)) {
			t.Errorf("missing skipped or unseen tests: %v", joined)
		}
	}
}

// Go rounds many fast tests to zero. Treating all of them as unknown and
// charging the median of slower tests can dominate the predicted wall time.
func TestHistoryRetainsZeroDurationsAndEstimatesOnlyUnseenTests(t *testing.T) {
	input := writeEvents(t, strings.ReplaceAll(sampleEvents, `"Elapsed":1}`, `"Elapsed":0}`))
	output, stderr, code := runTool(t, historyList+"TestNew\n", "compare", "-total", "2", "-timings", input, "-package", "shop")
	if code != 0 {
		t.Fatal(stderr)
	}
	var result struct {
		Imputed  int
		Balanced struct {
			Total float64 `json:"total_seconds"`
		}
	}
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatal(err)
	}
	if result.Imputed != 1 || result.Balanced.Total != 32 {
		t.Fatalf("expected only the new test to be estimated at 6 seconds: %s", output)
	}
}
