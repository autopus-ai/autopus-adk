package constraint_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/insajin/autopus-adk/pkg/constraint"
)

// TestCheck_CategoryFilterNoMatch verifies that category filter with no matching constraints returns nil.
func TestCheck_CategoryFilterNoMatch(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeTempFile(t, dir, "app.go", "package main\n\nfmt.Println(\"x\")\n")

	// CategoryTesting not present in sampleConstraints, so filterByCategory returns empty.
	opts := constraint.CheckOptions{
		Categories: []constraint.Category{constraint.CategoryTesting},
	}
	violations, err := constraint.Check(dir, sampleConstraints(), opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(violations) != 0 {
		t.Errorf("expected 0 violations, got %d", len(violations))
	}
}

// TestCheck_SkipsNodeModulesDir verifies that node_modules directory is skipped.
func TestCheck_SkipsNodeModulesDir(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	nmDir := filepath.Join(dir, "node_modules")
	if err := os.MkdirAll(nmDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeTempFile(t, nmDir, "lib.go", "package lib\nfmt.Println(\"nm\")\n")

	violations, err := constraint.Check(dir, sampleConstraints(), constraint.CheckOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(violations) != 0 {
		t.Errorf("expected 0 violations (node_modules skipped), got %d", len(violations))
	}
}

// TestCheck_SkipsTestdataDir verifies that testdata directory is skipped.
func TestCheck_SkipsTestdataDir(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	tdDir := filepath.Join(dir, "testdata")
	if err := os.MkdirAll(tdDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeTempFile(t, tdDir, "fixture.go", "package fixture\nfmt.Println(\"td\")\n")

	violations, err := constraint.Check(dir, sampleConstraints(), constraint.CheckOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(violations) != 0 {
		t.Errorf("expected 0 violations (testdata skipped), got %d", len(violations))
	}
}

// TestCheck_MultipleExtensions verifies extension filter allows multiple extensions.
func TestCheck_MultipleExtensions(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeTempFile(t, dir, "app.go", "package main\n\nfmt.Println(\"go\")\n")
	writeTempFile(t, dir, "app.ts", "// ts\nfmt.Println('ts')\n")
	writeTempFile(t, dir, "app.py", "# py\nfmt.Println('py')\n")

	opts := constraint.CheckOptions{
		Extensions: []string{".go", ".ts"},
	}
	violations, err := constraint.Check(dir, sampleConstraints(), opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// .go and .ts files both contain fmt.Println; .py is excluded.
	if len(violations) != 2 {
		t.Errorf("expected 2 violations, got %d", len(violations))
	}
}

// TestCheck_InaccessibleSubdir verifies that a sub-directory without execute permission is skipped.
func TestCheck_InaccessibleSubdir(t *testing.T) {
	t.Parallel()
	if os.Getuid() == 0 {
		t.Skip("running as root; permission check not enforced")
	}

	dir := t.TempDir()
	// Create a readable file in the top-level directory.
	writeTempFile(t, dir, "top.go", "package main\n\nfmt.Println(\"top\")\n")

	// Create a subdirectory with no execute permission so Walk triggers err != nil.
	subDir := filepath.Join(dir, "locked")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeTempFile(t, subDir, "sub.go", "package sub\nfmt.Println(\"sub\")\n")
	if err := os.Chmod(subDir, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(subDir, 0o755) })

	// Walk should skip the inaccessible entry and still return violations from the top-level file.
	violations, err := constraint.Check(dir, sampleConstraints(), constraint.CheckOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// top.go contains fmt.Println — at least 1 violation expected.
	if len(violations) < 1 {
		t.Errorf("expected at least 1 violation from top.go, got %d", len(violations))
	}
}

// TestCheck_UnreadableFile verifies that an unreadable file is skipped but reported via error.
// Violations from readable files are still returned alongside the scan error.
func TestCheck_UnreadableFile(t *testing.T) {
	t.Parallel()
	if os.Getuid() == 0 {
		t.Skip("running as root; permission check not enforced")
	}

	dir := t.TempDir()
	// Create two files; one will be made unreadable.
	writeTempFile(t, dir, "readable.go", "package main\n\nfmt.Println(\"hi\")\n")
	unreadable := writeTempFile(t, dir, "unreadable.go", "package main\n\nfmt.Println(\"locked\")\n")
	if err := os.Chmod(unreadable, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(unreadable, 0o644) })

	violations, err := constraint.Check(dir, sampleConstraints(), constraint.CheckOptions{})
	// Scan errors are now returned so the caller can decide how to handle them.
	if err == nil {
		t.Fatal("expected a scan error for the unreadable file, got nil")
	}
	if !strings.Contains(err.Error(), "scan errors in 1 file(s)") {
		t.Errorf("unexpected error format: %v", err)
	}
	// readable.go still contributes 1 violation — scanning continues after errors.
	if len(violations) != 1 {
		t.Errorf("expected 1 violation from readable.go, got %d", len(violations))
	}
}
