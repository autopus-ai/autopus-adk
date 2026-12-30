// Package live explores a disposable app and replays each acceptance scenario
// in a new browser before reporting its result.
package live

import (
	"bufio"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/qa/scenario"
	"gopkg.in/yaml.v3"
)

//go:embed browser.cjs
var script string

// Target limits browser authority to the local app the operator named.
func Target(raw string) (string, string, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "http" || (u.Hostname() != "127.0.0.1" && u.Hostname() != "localhost") || u.User != nil || strings.ContainsAny(raw, "?#\\") || strings.HasPrefix(u.Path, "//") || strings.Contains(u.Path, "..") || strings.Contains(u.Path, "\\") {
		return "", "", errors.New("--browser requires an HTTP loopback test URL (localhost or 127.0.0.1), without credentials, query or fragment")
	}
	return "http://" + u.Host, "/" + strings.TrimPrefix(u.EscapedPath(), "/"), nil
}

type view struct {
	Path       string `json:"path"`
	DOM        string `json:"dom"`
	Screenshot string `json:"screenshot"`
	Console    int    `json:"consoleErrors"`
	Network    int    `json:"failedRequests"`
	Error      string `json:"error,omitempty"`
	Assertion  bool   `json:"assertionFailed,omitempty"`
}

type session struct {
	dir     string
	cmd     *exec.Cmd
	in      io.WriteCloser
	out     *bufio.Scanner
	cancel  context.CancelFunc
	current view
}

func start(ctx context.Context, project, origin, path string) (*session, error) {
	dir, err := os.MkdirTemp("", "autopus-live-*")
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	cmd := exec.CommandContext(ctx, "node", "-e", script, origin, path, dir)
	cmd.Dir = project
	cmd.WaitDelay = 3 * time.Second
	s := &session{cmd: cmd, dir: dir, cancel: cancel}
	if s.in, err = cmd.StdinPipe(); err == nil {
		var pipe io.ReadCloser
		if pipe, err = cmd.StdoutPipe(); err == nil {
			s.out = bufio.NewScanner(pipe)
			s.out.Buffer(nil, 256*1024)
			err = cmd.Start()
			if err == nil {
				err = s.observe()
			}
		}
	}
	if err != nil {
		s.close()
		return nil, err
	}
	return s, nil
}

func (s *session) close() {
	if s.in != nil {
		_ = s.in.Close()
	}
	if s.cmd.Process != nil {
		timer := time.AfterFunc(5*time.Second, s.cancel)
		_ = s.cmd.Wait()
		timer.Stop()
	}
	s.cancel()
	// autopus:allow unsafe-write private process-owned temporary screenshots only
	_ = os.RemoveAll(s.dir)
}

func (s *session) observe() error {
	timer := time.AfterFunc(45*time.Second, s.cancel)
	defer timer.Stop()
	var v view
	if !s.out.Scan() || json.Unmarshal(s.out.Bytes(), &v) != nil {
		return errors.New("browser stopped without evidence; check local Playwright, Chromium and test server")
	}
	s.current = v
	if v.Error != "" {
		return errors.New(v.Error)
	}
	if filepath.Base(v.Screenshot) != v.Screenshot || !strings.HasSuffix(v.Screenshot, ".png") || v.Path == "" {
		return errors.New("incomplete browser evidence")
	}
	if info, err := os.Lstat(filepath.Join(s.dir, v.Screenshot)); err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		return errors.New("missing browser screenshot")
	}
	return nil
}

// wire preserves the scenario dialect, including inline locator fields.
func wire(step scenario.Step) ([]byte, error) {
	body, err := yaml.Marshal(step)
	if err != nil {
		return nil, err
	}
	var fields map[string]any
	if err = yaml.Unmarshal(body, &fields); err != nil {
		return nil, err
	}
	delete(fields, "ac")
	return json.Marshal(fields)
}

func (s *session) perform(step scenario.Step) error {
	data, err := wire(step)
	if err != nil {
		return err
	}
	if _, err = fmt.Fprintf(s.in, "%s\n", data); err != nil {
		return err
	}
	return s.observe()
}
