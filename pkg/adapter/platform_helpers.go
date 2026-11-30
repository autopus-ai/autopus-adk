package adapter

import "os/exec"

// DetectBinary reports whether a platform CLI binary is installed on PATH.
// A missing binary is a negative answer, not an error.
func DetectBinary(binary string) (bool, error) {
	_, err := exec.LookPath(binary)
	return err == nil, nil
}

// ApplyOptions applies each non-nil functional option to target in order.
func ApplyOptions[T any, O ~func(*T)](target *T, options []O) {
	for _, option := range options {
		if option != nil {
			option(target)
		}
	}
}
