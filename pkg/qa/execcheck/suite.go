package execcheck

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/qa/testscenario"
)

// Suite runs cases sequentially against one build snapshot per Go command.
// Its zero value is ready to use. Create a new Suite for each --all run.
type Suite struct {
	binaries       map[string]compiledBinary
	bytes          int64
	builds, reused int
}

type compiledBinary struct {
	data []byte
	mode os.FileMode
}

// BuildCounts reports attempted cacheable builds and successful per-case copies.
func (s *Suite) BuildCounts() (built, reused int) { return s.builds, s.reused }

// Keep the optimization bounded even for a suite with many distinct tools.
const suiteBytesLimit = 256 << 20

// Only a simple, single-output Go build has a reusable product. Other builds
// may populate the project itself or rely on per-case side effects.
func goOutput(build []string) (string, bool) {
	if len(build) < 5 || build[0] != "go" || build[1] != "build" {
		return "", false
	}
	args := build[2:]
	if args[0] == "-buildvcs=false" {
		args = args[1:]
	}
	if len(args) != 3 || args[0] != "-o" || strings.Contains(args[2], "$") || strings.HasPrefix(args[2], "-") {
		return "", false
	}
	name, ok := strings.CutPrefix(args[1], testscenario.PlaceholderBin+"/")
	return name, ok && testscenario.SafeRelPath(name) && filepath.Base(name) == name
}

func (s *Suite) build(ctx context.Context, timeout time.Duration, project, bin string, raw, expanded []string) (Result, error) {
	name, ok := goOutput(raw)
	if s == nil || !ok {
		return run(ctx, timeout, project, expanded, "")
	}
	key := project + "\x00" + strings.Join(raw, "\x00")
	if binary, found := s.binaries[key]; found {
		if err := binary.restore(bin, name); err != nil {
			return Result{}, err
		}
		s.reused++
		return Result{}, nil
	}
	s.builds++
	res, err := run(ctx, timeout, project, expanded, "")
	if err == nil && res.ExitCode == 0 {
		s.remember(key, bin, name)
	}
	return res, err
}

// Snapshot before handing the binary to the first case. Cases can replace
// their own files without ever receiving a link to another case's product.
func (s *Suite) remember(key, bin, name string) {
	root, err := os.OpenRoot(bin)
	if err != nil {
		return
	}
	defer func() { _ = root.Close() }()
	info, err := root.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > suiteBytesLimit-s.bytes {
		return
	}
	f, err := root.Open(name)
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()
	data := make([]byte, info.Size())
	if _, err := io.ReadFull(f, data); err != nil {
		return
	}
	if s.binaries == nil {
		s.binaries = make(map[string]compiledBinary)
	}
	s.binaries[key] = compiledBinary{data, info.Mode().Perm()}
	s.bytes += int64(len(data))
}

func (b compiledBinary) restore(bin, name string) error {
	info, err := os.Lstat(bin)
	if err != nil {
		return err
	}
	if !info.IsDir() || filepath.Base(name) != name {
		return errors.New("unsafe QA binary path")
	}
	root, err := os.OpenRoot(bin)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	// autopus:allow unsafe-write Exclusive creation of a single basename under a fresh private os.Root.
	f, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, b.mode)
	if err != nil {
		return err
	}
	_, err = f.Write(b.data)
	return errors.Join(err, f.Close())
}
