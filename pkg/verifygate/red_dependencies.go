package verifygate

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/insajin/autopus-adk/pkg/checklist"
)

// A setup script or lifecycle hook may patch installed files. In that case
// isolate every dependency directory reachable by the replay, including
// hoisted modules. Never fall back to a link after a copy error.
func prepareNodeModules(ctx context.Context, root, scratch string, tests []string) error {
	p := nodeProjectAt(scratch)
	isolate := false
	for _, f := range tests {
		scripts := p.packages[p.owner(f)].Scripts
		if strings.Contains(scripts["test"], "&&") || scripts["pretest"] != "" || scripts["posttest"] != "" || scripts["test:node-suites"] != "" {
			isolate = true
			break
		}
	}
	return stageNodeModules(ctx, root, scratch, tests, isolate)
}

func copyModules(ctx context.Context, srcDir string, dst *os.Root, rel string) (err error) {
	src, err := os.OpenRoot(srcDir)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, src.Close()) }()
	if _, err := dst.Lstat(rel); !errors.Is(err, fs.ErrNotExist) {
		return errors.New("dependency destination already exists or is unsafe")
	}
	if err := checklist.EnsureDirs(dst, filepath.ToSlash(rel)); err != nil {
		return err
	}
	out, err := dst.OpenRoot(rel)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, out.Close()) }()
	return fs.WalkDir(src.FS(), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if name == "." {
			return nil
		}
		name = filepath.FromSlash(name)
		switch {
		case d.IsDir():
			return out.Mkdir(name, 0755)
		case d.Type()&fs.ModeSymlink != 0:
			target, err := src.Readlink(name)
			if err != nil {
				return err
			}
			// Relative links within the snapshot (including .bin) retain their
			// original targets. Never recreate a link into the working tree.
			if filepath.IsAbs(target) || !filepath.IsLocal(filepath.Join(filepath.Dir(name), target)) {
				return errors.New("dependency link escapes snapshot")
			}
			if _, err := src.Stat(name); err != nil {
				return err
			}
			return out.Symlink(target, name)
		case d.Type().IsRegular():
			return copyModuleFile(src, out, name)
		default:
			return errors.New("unsupported dependency file")
		}
	})
}

func copyModuleFile(src, out *os.Root, name string) error {
	f, err := src.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	// autopus:allow unsafe-write private os.Root snapshot, exclusive creation in newly created directories
	dest, err := out.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, info.Mode().Perm())
	if err != nil {
		return err
	}
	_, err = io.Copy(dest, f)
	return errors.Join(err, dest.Close())
}
