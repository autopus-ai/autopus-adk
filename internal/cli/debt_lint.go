package cli

// debtSafeWriters are the project's declared safe write helpers
// (lint.safe_write_helpers).
func debtSafeWriters(root string) []string {
	if cfg := nearestConfig(root); cfg != nil {
		return cfg.Lint.SafeWriteHelpers
	}
	return nil
}
