package content

import (
	"testing"
)

func TestSkillCatalog_NilReceivers(t *testing.T) {
	var c *SkillCatalog
	if got := c.List(); got != nil {
		t.Errorf("nil List = %v, want nil", got)
	}
	if _, ok := c.Get("x"); ok {
		t.Error("nil Get must return false")
	}
}
