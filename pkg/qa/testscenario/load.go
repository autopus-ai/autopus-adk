package testscenario

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/insajin/autopus-adk/pkg/adapter"
)

const codeParseInvalid = "qa_test_scenario_parse_invalid"

// ParseBytes decodes and validates one document. name becomes Document.Path
// and the error path; callers pass a base name or a label for agent output.
//
// Unknown keys are rejected because a misspelled field is otherwise dropped
// in silence, and a case that silently lost its check reads as verified.
func ParseBytes(name string, body []byte) (Document, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(body))
	decoder.KnownFields(true)
	var doc Document
	if err := decoder.Decode(&doc); err != nil {
		if errors.Is(err, io.EOF) {
			return Document{}, invalid(name, codeParseInvalid, "file holds no YAML document")
		}
		return Document{}, invalid(name, codeParseInvalid, "%s", err.Error())
	}
	// A second document would be dropped unread; only an empty trailing
	// separator is harmless.
	for {
		var extra any
		err := decoder.Decode(&extra)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil || extra != nil {
			return Document{}, invalid(name, codeParseInvalid, "file must hold exactly one YAML document")
		}
	}
	doc.Path = name
	normalize(&doc)
	if err := Validate(doc); err != nil {
		return Document{}, err
	}
	return doc, nil
}

// normalize trims identity fields so downstream ids match what Validate
// accepted. argv is left alone: its bytes are what exec receives.
func normalize(doc *Document) {
	doc.SchemaVersion = strings.TrimSpace(doc.SchemaVersion)
	doc.Spec = strings.TrimSpace(doc.Spec)
	for index := range doc.Cases {
		c := &doc.Cases[index]
		c.ID = strings.TrimSpace(c.ID)
		c.Ac = strings.TrimSpace(c.Ac)
		c.Kind = strings.TrimSpace(c.Kind)
		c.Automation.Type = strings.TrimSpace(c.Automation.Type)
		c.Automation.Scenario = strings.TrimSpace(c.Automation.Scenario)
	}
}

// LoadFile reads one document; its Path is the file's base name.
func LoadFile(path string) (Document, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return Document{}, err
	}
	doc, err := ParseBytes(filepath.Base(path), body)
	if err != nil {
		return Document{}, err
	}
	return applyMappings(path, doc)
}

// LoadDir reads active scenarios and retained hunt regressions.
func LoadDir(projectDir string) ([]Document, error) {
	files, err := ActiveFiles(projectDir)
	if err != nil {
		return nil, err
	}
	for i, rel := range files {
		files[i] = filepath.Join(projectDir, rel)
	}
	return loadPaths(files)
}

// LoadCandidates reads every generated document under CandidatesDirRel.
func LoadCandidates(projectDir string) ([]Document, error) {
	return loadGlob(filepath.Join(projectDir, CandidatesDirRel))
}

// loadGlob is non-recursive so the candidates directory never leaks into the
// active set. It fails closed: a partial set would report fewer cases than
// the project declared.
func loadGlob(dir string) ([]Document, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.yaml"))
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	return loadPaths(paths)
}

func loadPaths(paths []string) ([]Document, error) {
	out := make([]Document, 0, len(paths))
	for _, path := range paths {
		doc, err := LoadFile(path)
		if err != nil {
			return nil, err
		}
		out = append(out, doc)
	}
	return out, nil
}

// RegressionDirRel contains project-owned, versionable hunt regressions.
var RegressionDirRel = filepath.Join("qa", "regressions")

// ActiveFiles lists only active, regular scenario YAMLs for the exec runner,
// Stop planning and cache invalidation. Candidates have no effect before promotion.
func ActiveFiles(root string) ([]string, error) {
	var names []string
	seen := map[string]bool{}
	for _, base := range []string{DirRel, RegressionDirRel} {
		dir, err := adapter.SafeWorkspacePath(root, base)
		if err != nil {
			return nil, err
		}
		entries, err := os.ReadDir(dir)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			name := e.Name()
			if !activeName(base, name) {
				continue
			}
			if !e.Type().IsRegular() {
				return nil, errors.New("scenario must be a regular file")
			}
			if seen[name] {
				return nil, fmt.Errorf("ambiguous active scenario filename: %s", name)
			}
			seen[name] = true
			names = append(names, filepath.ToSlash(filepath.Join(base, name)))
		}
	}
	return names, nil
}

func activeName(base, name string) bool {
	return strings.HasSuffix(name, ".yaml") && (base == DirRel || base == RegressionDirRel && strings.HasPrefix(name, "hunt-"))
}

// ActiveRoot recognizes the same project-owned files as ActiveFiles, leaving
// standalone fixtures and candidates outside the evidence and mapping paths.
func ActiveRoot(file string) (string, bool) {
	dir, name := filepath.Dir(file), filepath.Base(file)
	for _, base := range []string{DirRel, RegressionDirRel} {
		root := filepath.Clean(strings.TrimSuffix(dir, base))
		if activeName(base, name) && filepath.Join(root, base) == dir {
			return root, true
		}
	}
	return "", false
}
