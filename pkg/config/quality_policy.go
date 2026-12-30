package config

const (
	SupervisorModelPolicyInherit = "inherit"
	SupervisorModelPolicyQuality = "quality"
)

// Legacy quality values are still readable, but cannot override the
// primary Codex session or a model the user configured in their own file.
func (QualityConf) EffectiveSupervisorModelPolicy() string {
	return SupervisorModelPolicyInherit
}

func (QualityConf) ManagesSupervisorModel() bool { return false }

func (q QualityConf) IsValidSupervisorModelPolicy() bool {
	switch q.SupervisorModelPolicy {
	case "", SupervisorModelPolicyInherit, SupervisorModelPolicyQuality:
		return true
	default:
		return false
	}
}

// OmitDefaultAssignments keeps shipped tier tables out of a new project.
// Never remove an edited row, a named preset or an effort chosen by a user.
func (q *QualityConf) OmitDefaultAssignments() {
	for name, preset := range q.Presets {
		if status, builtin := ClassifyBuiltinQualityPreset(*q, name); builtin && status.Class == BuiltinQualityPresetCurrent && len(preset.Efforts) == 0 {
			delete(q.Presets, name)
		}
	}
}
