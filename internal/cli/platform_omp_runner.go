package cli

import "github.com/insajin/autopus-adk/pkg/adapter/omp"

// newOMPOperatorExecRunner returns the bounded OMP runner the platform
// operator commands use: the model doctor's allowlist under its own name.
func newOMPOperatorExecRunner() *ompModelDoctorExecRunner {
	process, err := omp.NewOMPInstalledModelProbeProcess("omp", ompModelDoctorProbeOutput)
	return &ompModelDoctorExecRunner{process: process, pinErr: err, purpose: "operator"}
}
