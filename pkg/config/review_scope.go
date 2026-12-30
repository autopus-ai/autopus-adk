package config

import (
	"fmt"
	"regexp"

	"github.com/insajin/autopus-adk/pkg/detect"
)

// Keep provider model IDs opaque. They are data, never shell arguments or
// fragments of frontmatter supplied by the user.
var reviewModelID = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._:-]{0,127}$`)

func validateReviewModels(name string, entry ProviderEntry) error {
	if entry.CodeReviewModel != "" && ((name != detect.ProviderCodex && name != detect.ProviderClaude) || !reviewModelID.MatchString(entry.CodeReviewModel)) {
		return fmt.Errorf("invalid code_review_model for %q", name)
	}
	if entry.SpecReviewModel != "" && ((name != detect.ProviderCodex && name != detect.ProviderClaude && name != detect.ProviderGemini) || entry.Backend != "" || !reviewModelID.MatchString(entry.SpecReviewModel)) {
		return fmt.Errorf("invalid spec_review_model for %q", name)
	}
	return nil
}

// CodeReviewProfile is restricted to the native reviewer. No managed effort
// is attached to an explicit model.
func (c *HarnessConfig) CodeReviewProfile(provider string) (model, effort string) {
	if c == nil {
		return "", ""
	}
	return c.Orchestra.Providers[provider].CodeReviewModel, ""
}
