package cli

import (
	"fmt"
	"slices"
	"strings"

	"github.com/insajin/autopus-adk/pkg/config"
)

// Title each legacy effort edit with its group or role.
const composeEffortTitle = "%s effort"

// composeEffortForm is one effort select: its options and the efforts each
// level leaves in the tab's working composition.
type composeEffortForm struct {
	tab     *composeEffortTab
	title   string
	options []composeOption[string]
	chosen  map[string]map[string]string
}

// Effort overrides in legacy presets are metadata. A session may use an
// arbitrary model, so a catalog cannot tell us its actual effort here.
func (f *composeFormRun) effortForm(labeler composeLabeler, _ map[string]string, subject string, members []string) *composeEffortForm {
	tab := labeler.effort
	if tab == nil || len(members) == 0 {
		return nil
	}
	form := &composeEffortForm{tab: tab, title: fmt.Sprintf(composeEffortTitle, subject), chosen: make(map[string]map[string]string)}
	var stored []string
	for _, agent := range members {
		value := tab.working[agent]
		if value == "" {
			value = "-"
		}
		if !slices.Contains(stored, value) {
			stored = append(stored, value)
		}
	}
	form.options = []composeOption[string]{{f.form.Keep + " — " + strings.Join(stored, " / "), ""}}
	for _, level := range config.QualityEfforts() {
		form.options = append(form.options, composeOption[string]{level, level})
		form.chosen[level] = composeEffortsWith(tab.working, members, level)
	}
	const clearValue = "clear"
	form.options = append(form.options, composeOption[string]{f.form.EffortClear, clearValue})
	form.chosen[clearValue] = composeEffortsWith(tab.working, members, "")
	return form
}

// ask asks the select and keeps the chosen level's efforts.
func (e *composeEffortForm) ask(f *composeFormRun) (string, error) {
	level, err := composeSelect(f.cmd, e.title, "", e.options, "")
	if err == nil && level != "" {
		e.tab.working = e.chosen[level]
	}
	return level, err
}
