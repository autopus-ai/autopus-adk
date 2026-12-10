package cli

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// The review instruction lists the class tags by hand; every checklist
// class must be offered, or reviewers can never tag a finding with it.
func TestReviewHowText_OffersEveryChecklistClass(t *testing.T) {
	for _, c := range harnessfb.DefectClasses {
		assert.Contains(t, reviewHowText, "`class: "+c.ID+"`")
	}
}
