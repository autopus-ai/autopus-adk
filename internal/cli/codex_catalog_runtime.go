package cli

import (
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/pelletier/go-toml/v2"

	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/insajin/autopus-adk/pkg/privatedir"
)

// This timeout applies only to the execution-account integrity check.
// Reviews do not run an external binary to select the user's model.
const codexRuntimeCatalogTimeout = 5 * time.Second

// The read-only sandbox ignores user config, including any tools it would
// enable. Carry over only these two scalar preferences from the active home.
func codexUserProfile() config.CodexProfile {
	home := os.Getenv("CODEX_HOME")
	if home == "" {
		root, err := os.UserHomeDir()
		if err != nil {
			return config.CodexProfile{}
		}
		home = filepath.Join(root, ".codex")
	}
	if !filepath.IsAbs(home) {
		return config.CodexProfile{}
	}
	info, err := os.Lstat(filepath.Join(home, "config.toml"))
	if err != nil || !info.Mode().IsRegular() || info.Size() > 1<<20 {
		return config.CodexProfile{}
	}
	body, err := privatedir.ReadFile(home, "config.toml")
	var pref struct {
		Profile string `toml:"profile"`
		Model   string `toml:"model"`
		Effort  string `toml:"model_reasoning_effort"`
	}
	if err != nil || toml.Unmarshal(body, &pref) != nil || pref.Profile != "" {
		return config.CodexProfile{}
	}
	var profile config.CodexProfile
	if len(pref.Model) <= config.MaxCodexCatalogSlugBytes && reviewCodexSlug.MatchString(pref.Model) && !dangerousProviderArg(pref.Model) {
		profile.Model = pref.Model
	}
	switch pref.Effort {
	case "none", "minimal", "low", "medium", "high", "xhigh", "max", "ultra", "persistent":
		profile.Effort = pref.Effort
	}
	return profile
}

var readCodexUserProfile = codexUserProfile

func inheritReadOnlyCodexArgs(args []string) []string {
	hasModel := findReviewArg(args, reviewCodexRow.model).found
	hasEffort := findReviewCodexEffort(args).found
	if hasModel && hasEffort {
		return args
	}
	pref := readCodexUserProfile()
	if !hasModel && pref.Model != "" {
		args = append(args, "-m", pref.Model)
	}
	if !hasEffort && pref.Effort != "" {
		args = append(args, "-c", "model_reasoning_effort="+strconv.Quote(pref.Effort))
	}
	return args
}
