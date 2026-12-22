package services

import (
	"context"
	"os/exec"
)

// Runner abstracts command execution for interface-dispatch checks.
type Runner interface {
	Run(value string) error
}

// OtherRunner declares the same method name with a different signature.
type OtherRunner interface {
	Run(context.Context) error
}

// ShellRunner implements Runner with the command execution API.
type ShellRunner struct{}

// AlternateRunner is a second concrete implementation of Runner.
type AlternateRunner struct{}

// Run implements Runner without performing an external command.
func (AlternateRunner) Run(string) error { return nil }

// Run executes a shell command.
func (ShellRunner) Run(value string) error {
	return exec.Command("sh", "-c", value).Run()
}

// NewShellRunner returns the interface implementation used by the handler.
func NewShellRunner() Runner {
	return ShellRunner{}
}

// RunWithInterface dispatches through the Runner interface.
func RunWithInterface(r Runner, value string) error {
	return r.Run(value)
}

// RunPair places two same-line interface calls at distinct source columns.
func RunPair(r Runner, value string) { _ = r.Run(value); _ = r.Run(value) }

// RunWithOtherInterface calls the different same-named interface method.
func RunWithOtherInterface(r OtherRunner, ctx context.Context) error {
	return r.Run(ctx)
}

// RunWithConcrete dispatches directly to a known concrete receiver.
func RunWithConcrete(value string) error {
	return ShellRunner{}.Run(value)
}
