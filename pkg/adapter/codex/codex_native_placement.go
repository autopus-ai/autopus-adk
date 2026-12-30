package codex

import "errors"

// Deprecated: Inherited roles never require a catalog placement.
var ErrCodexNativePlacementUnavailable = errors.New("Codex managed native placement unavailable")
