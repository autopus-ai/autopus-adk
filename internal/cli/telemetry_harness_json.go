package cli

import "github.com/insajin/autopus-adk/pkg/experiment"

func rejectHarnessDuplicateKeys(data []byte) error { return experiment.DecodeEvidence(data, nil) }
