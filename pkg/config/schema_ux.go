package config

import "fmt"

// UX gate modes (ux.gate).
const (
	UXGateBlock = "block"
	UXGateWarn  = "warn"
	UXGateOff   = "off"
)

// UXConf configures the UX-first gate: a new or largely rewritten
// screen needs references to real product UI (`auto ux refs`) before the Stop
// hook lets the session end. The key
// is never written by init or update: an older binary rejects unknown keys,
// and the defaults apply when it is absent.
type UXConf struct {
	// Gate is block (default), warn or off.
	Gate string `yaml:"gate,omitempty"`
	// ScreenGlobs replace the framework defaults for what counts as a
	// screen file ("**" matches any number of directories).
	ScreenGlobs []string `yaml:"screen_globs,omitempty"`
}

// GateMode resolves the gate mode; unset is block.
func (u UXConf) GateMode() string {
	if u.Gate == "" {
		return UXGateBlock
	}
	return u.Gate
}

// Validate rejects a gate mode outside the three supported values and an
// empty screen glob, which would match nothing and read as "no screens".
func (u UXConf) Validate() error {
	switch u.Gate {
	case "", UXGateBlock, UXGateWarn, UXGateOff:
	default:
		return fmt.Errorf("ux.gate: %q must be %q, %q or %q", u.Gate, UXGateBlock, UXGateWarn, UXGateOff)
	}
	for _, g := range u.ScreenGlobs {
		if g == "" {
			return fmt.Errorf("ux.screen_globs: an entry is empty")
		}
	}
	return nil
}
