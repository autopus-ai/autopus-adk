package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/insajin/autopus-adk/pkg/adapter"
)

// A manual attestation is separate from runner evidence and cannot supersede
// the failure of an executable scenario.
func validateManualRecord(root, rel, spec, ac string) error {
	path, err := adapter.SafeWorkspacePath(root, rel)
	if err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 1<<20 {
		return errors.New("invalid manual evidence file")
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var record struct{ Spec, AC, Status, Detail string }
	if json.Unmarshal(body, &record) != nil || record.Spec != spec || record.AC != ac || record.Status != "passed" || record.Detail == "" {
		return errors.New("manual evidence requires JSON with matching spec and ac, status passed and nonempty detail")
	}
	return nil
}

func (link intentLink) digest(root, scope string) (string, error) {
	paths := map[string]string{}
	budget := treeFingerprintMaxBytes
	names := append([]string{}, link.Sources...)
	names = append(names, link.Tests...)
	if link.Evidence != "" {
		names = append(names, link.Evidence)
	}
	for _, name := range names {
		if !filepath.IsLocal(name) {
			return "", errors.New("links must stay inside the project")
		}
		full, err := adapter.SafeWorkspacePath(root, name)
		if err != nil {
			return "", err
		}
		info, err := os.Lstat(full)
		if err != nil || !info.Mode().IsRegular() {
			return "", fmt.Errorf("missing or unsafe linked file %s", name)
		}
		paths[name], err = pathDigest(root, name, &budget)
		if err != nil {
			return "", err
		}
	}
	return digestBytes([]byte(scope + treeFingerprint(paths))), nil
}

func (row *criterionTrace) assess(root, scope string, link intentLink, cases []qaCaseResult) {
	row.Sources, row.Tests, row.Evidence, row.Cases = link.Sources, link.Tests, link.Evidence, cases
	if len(row.Sources) == 0 {
		row.Issues = append(row.Issues, "missing implementation")
	}
	if len(row.Tests) == 0 && len(cases) == 0 {
		row.Issues = append(row.Issues, "missing tests")
	}
	digest, err := link.digest(root, scope)
	manual := link.Evidence != "" && err == nil && digest == link.Attestation
	if err != nil || link.Evidence != "" && !manual {
		row.Issues = append(row.Issues, "stale links or evidence")
	}
	if len(row.Tests) > 0 && !manual {
		row.Issues = append(row.Issues, "unverified test files")
	}
	for i, c := range cases {
		if c.Status == "manual" && manual {
			row.Cases[i].Status = "attested"
			row.Cases[i].Finished = link.AttestedAt
			continue
		}
		if c.Status != "passed" {
			row.Issues = append(row.Issues, c.ID+": "+c.Status)
		}
	}
	row.Status = "passed"
	if len(row.Issues) > 0 {
		row.Status = "incomplete"
	}
}
