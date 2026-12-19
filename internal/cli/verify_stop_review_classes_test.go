package cli

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

func TestReviewHowText_OffersEveryChecklistClass(t *testing.T) {
	for _, c := range harnessfb.DefectClasses {
		assert.Contains(t, reviewHowText, "`class: "+c.ID+"`")
	}
}

// Both review rounds must ask for cross-path verification and offer the tag.
func TestReviewHowText_ChecksRelatedPaths(t *testing.T) {
	for _, prompt := range []string{followupLightReason, followupFullReason} {
		assert.Contains(t, prompt, "affected entry points")
		assert.Contains(t, prompt, "`class: symptom-fix`")
		assert.Contains(t, prompt, "`class: other(")
	}
}
