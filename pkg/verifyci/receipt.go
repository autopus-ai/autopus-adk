package verifyci

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"

	"github.com/insajin/autopus-adk/pkg/cireport"
	"github.com/insajin/autopus-adk/pkg/processprobe"
)

const maxProofBytes = 4 << 20

// Use the authenticated GitHub CLI only for bounded read requests. Never
// extract an archive, execute its contents or print provider stderr.
type githubReader struct{}

func (githubReader) Get(ctx context.Context, endpoint string) ([]byte, error) {
	args := []string{"api", "--hostname", "github.com"}
	if strings.HasSuffix(endpoint, "/zip") {
		args = append(args, "--allow-escape-sequences")
	}
	cmd := exec.CommandContext(ctx, "gh", append(args, endpoint)...)
	return processprobe.OutputLimited(cmd, maxProofBytes)
}

type artifactPage struct {
	Total     int `json:"total_count"`
	Artifacts []struct {
		ID      int64  `json:"id"`
		Name    string `json:"name"`
		Digest  string `json:"digest"`
		Expired *bool  `json:"expired"`
		Size    int    `json:"size_in_bytes"`
		Run     struct {
			ID  int64  `json:"id"`
			SHA string `json:"head_sha"`
		} `json:"workflow_run"`
	} `json:"artifacts"`
}

func checkReceipt(ctx context.Context, api cireport.API, repo string, run VerifiedRun, env string, packages []string) error {
	name := fmt.Sprintf("autopus-stop-go-%d-%d", run.ID, run.Attempt)
	endpoint := fmt.Sprintf("repos/%s/actions/runs/%d/artifacts?name=%s&per_page=100", repo, run.ID, name)
	var page artifactPage
	if err := githubRead(ctx, api, endpoint, "artifact", &page); err != nil {
		return err
	}
	if page.Total != 1 || len(page.Artifacts) != 1 {
		return errors.New("missing or ambiguous Go evidence artifact")
	}
	a := page.Artifacts[0]
	if a.ID <= 0 || a.Name != name || a.Expired == nil || *a.Expired || a.Size <= 0 || a.Size > maxProofBytes || a.Run.ID != run.ID || a.Run.SHA != run.SHA {
		return errors.New("invalid or expired CI evidence artifact")
	}
	raw, err := api.Get(ctx, fmt.Sprintf("repos/%s/actions/artifacts/%d/zip", repo, a.ID))
	if err != nil {
		return errors.New("cannot download CI evidence")
	}
	if len(raw) != a.Size || fmt.Sprintf("sha256:%x", sha256.Sum256(raw)) != a.Digest {
		return errors.New("CI evidence size or digest mismatch")
	}
	proof, err := decodeReceipt(raw)
	if err != nil {
		return err
	}
	if proof.Schema != Schema || proof.Repository != repo || proof.SHA != run.SHA || proof.Tree != run.Tree || proof.RunID != run.ID || proof.Attempt != run.Attempt {
		return errors.New("CI receipt does not match run, attempt, commit or tree")
	}
	if env == "" || proof.Environment != env {
		return fmt.Errorf("Go environment mismatch (local %q, CI %q)", env, clipEnvironment(proof.Environment))
	}
	covered := make(map[string]bool)
	for _, pkg := range proof.Packages {
		if pkg == "" || covered[pkg] {
			return errors.New("CI package evidence incomplete or ambiguous")
		}
		covered[pkg] = true
	}
	if len(packages) == 0 {
		return errors.New("local package scope unavailable")
	}
	for _, pkg := range packages {
		if !covered[pkg] {
			return fmt.Errorf("CI did not cover package %q", pkg)
		}
	}
	return nil
}

func clipEnvironment(s string) string {
	if len(s) > 64 {
		return "invalid"
	}
	return s
}

func decodeReceipt(body []byte) (GoTestReceipt, error) {
	var proof GoTestReceipt
	r, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil || len(r.File) != 1 || r.File[0].Name != "receipt.json" || !r.File[0].Mode().IsRegular() || r.File[0].UncompressedSize64 > maxProofBytes {
		return proof, errors.New("invalid CI evidence archive")
	}
	file, err := r.File[0].Open()
	if err != nil {
		return proof, errors.New("cannot read CI evidence archive")
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(io.LimitReader(file, maxProofBytes+1))
	if err != nil || len(data) > maxProofBytes {
		return proof, errors.New("damaged or oversized CI receipt")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if dec.Decode(&proof) != nil || dec.Decode(new(any)) != io.EOF {
		return proof, errors.New("invalid Go receipt")
	}
	return proof, nil
}
