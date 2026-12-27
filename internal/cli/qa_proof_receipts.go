package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/insajin/autopus-adk/pkg/qa/capture"
	"github.com/insajin/autopus-adk/pkg/qa/evidence"
	"github.com/insajin/autopus-adk/pkg/qa/scenario"

	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/insajin/autopus-adk/pkg/qa/hunt"
	qarelease "github.com/insajin/autopus-adk/pkg/qa/release"
	qarun "github.com/insajin/autopus-adk/pkg/qa/run"
)

// Runtime outputs do not change the scope. Active GUI definitions, pack
// inputs and repro scripts must invalidate proof just as exec inputs do.
func proofScope(ctx context.Context, root string) (string, error) {
	base, err := qaScope(ctx, root)
	if err != nil {
		return "", err
	}
	inputs := map[string]string{}
	budget := treeFingerprintMaxBytes
	for _, rel := range []string{".autopus/qa/scenarios", ".autopus/qa/journeys", hunt.Dir + "/findings"} {
		path, err := adapter.SafeWorkspacePath(root, rel)
		if err != nil {
			return "", err
		}
		err = filepath.WalkDir(path, func(p string, d os.DirEntry, err error) error {
			if os.IsNotExist(err) && p == path {
				return nil
			}
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			if !d.Type().IsRegular() {
				return errors.New("unsafe QA evidence input")
			}
			if !strings.HasSuffix(p, ".yaml") && d.Name() != "finding.json" && d.Name() != hunt.ReproFile {
				return nil
			}
			name, err := filepath.Rel(root, p)
			if err != nil {
				return err
			}
			inputs[name], err = pathDigest(root, name, &budget)
			return err
		})
		if err != nil {
			return "", err
		}
	}
	return digestBytes([]byte(base + treeFingerprint(inputs))), nil
}

const huntProofFile = "hunt-proof.json"

type huntReceipt struct {
	Schema            string `json:"schema"`
	Scope             string `json:"scope"`
	Count             int    `json:"count"`
	Complete          bool   `json:"complete"`
	ObservationDigest string `json:"observation_digest,omitempty"`
}

func recordHunt(ctx context.Context, dir, only, explored string, results []hunt.Result, invalid int) error {
	root, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	lock, err := qaStateLock(ctx, root)
	if err != nil {
		return err
	}
	defer func() { _ = lock.Unlock() }()
	scope, err := proofScope(ctx, root)
	if err != nil {
		return err
	}
	r := huntReceipt{Schema: proofSchema, Scope: scope, Count: len(results), Complete: only == "" && invalid == 0}
	if strings.TrimSpace(explored) != "" {
		r.ObservationDigest = digestBytes([]byte(explored))
	}
	if len(results) == 0 && r.ObservationDigest == "" {
		r.Complete = false
	}
	for _, f := range results {
		if f.Status != hunt.NotReproduced || len(f.Runs) == 0 {
			r.Complete = false
		}
	}
	return saveQAState(root, huntProofFile, r)
}

type journeyReceipt struct {
	Schema        string `json:"schema"`
	Scope         string `json:"scope"`
	Journey       string `json:"journey"`
	Capture       string `json:"capture,omitempty"`
	CaptureDigest string `json:"capture_digest,omitempty"`
	Manifest      string `json:"manifest"`
	Digest        string `json:"digest"`
	Passed        bool   `json:"passed"`
}

func journeyProofFile(id string) string { return "journey-" + digestBytes([]byte(id)) + ".json" }

func manifestDigest(root, rel string) (string, error) {
	if !filepath.IsLocal(rel) {
		return "", errors.New("invalid manifest path")
	}
	if _, err := adapter.SafeWorkspacePath(root, rel); err != nil {
		return "", err
	}
	budget := treeFingerprintMaxBytes
	d, err := pathDigest(root, rel, &budget)
	if d == "deleted" {
		return "", errors.New("missing manifest")
	}
	return d, err
}

func recordJourneys(ctx context.Context, root, before string, result qarun.Result) error {
	if before == "" || result.DryRun || len(result.AdapterResults) == 0 {
		return nil
	}
	lock, err := qaStateLock(ctx, root)
	if err != nil {
		return err
	}
	defer func() { _ = lock.Unlock() }()
	observed := qarelease.ObservedJourneys(root, result)
	for i, a := range result.AdapterResults {
		r := journeyReceipt{Schema: proofSchema, Scope: before, Journey: a.JourneyID, Manifest: a.QAMESHManifestPath}
		r.Digest, err = manifestDigest(root, r.Manifest)
		r.Passed = err == nil && observed[i].Status == qarelease.Verified && result.Status == "passed"
		if r.Passed {
			m, err := evidence.LoadManifest(filepath.Join(root, r.Manifest))
			if err != nil {
				return err
			}
			for _, artifact := range m.Artifacts {
				if artifact.Kind == capture.ArtifactKind && filepath.IsLocal(artifact.Path) {
					r.Capture = filepath.Join(filepath.Dir(r.Manifest), artifact.Path)
					r.CaptureDigest, err = manifestDigest(root, r.Capture)
					if err != nil {
						return err
					}
				}
			}
		}
		if err := saveQAState(root, journeyProofFile(a.JourneyID), r); err != nil {
			return err
		}
	}
	return nil
}

func verifyJourneyReceipt(root, scope, id, scenarioID string, screens ...string) error {
	var r journeyReceipt
	if err := readQAState(root, journeyProofFile(id), proofSchema, &r); err != nil || id == "" || !r.Passed || r.Scope != scope || r.Journey != id {
		return fmt.Errorf("missing or unsuccessful journey %q", id)
	}
	if d, err := manifestDigest(root, r.Manifest); err != nil || d != r.Digest {
		return fmt.Errorf("stale manifest for %s", id)
	}
	if len(screens) == 0 {
		return nil
	}
	d, err := manifestDigest(root, r.Capture)
	if err != nil || d != r.CaptureDigest {
		return errors.New("missing or stale GUI capture")
	}
	index, err := capture.LoadIndex(filepath.Join(root, r.Capture))
	if err != nil || index.JourneyID != id || capture.Validate(index) != nil {
		return errors.New("invalid GUI capture")
	}
	if err := checkProofReplay(root, index, scenarioID); err != nil {
		return err
	}
	return checkProofScreens(index, scenarioID, screens)
}

func checkProofScreens(index capture.Index, scenarioID string, screens []string) error {
	// The shipped Playwright fixture starts each step slug with the spec
	// path relative to testDir. A passing sibling may use the same screen ID.
	prefix := scenario.GeneratedDirName + "-" + scenarioID + ".spec.ts-"
	passed := map[string]bool{}
	for _, step := range index.Steps {
		if step.Status == capture.StatusPassed && strings.HasPrefix(step.StepID, prefix) {
			passed[step.ScreenRef] = true
		}
	}
	for _, screen := range screens {
		if !passed[screen] {
			return fmt.Errorf("missing passing capture for screen %s", screen)
		}
	}
	return nil
}
