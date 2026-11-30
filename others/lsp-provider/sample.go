// Package sample supplies stable declaration and occurrence coordinates for LSP tests.
package sample

// Caller invokes Target and reads Value.
func Caller() {
	Target()
	_ = Value
}

// Target is a separately addressable call target.
func Target() {}

// Contract is implemented by Concrete.
type Contract interface{ Run() }

// Concrete provides the implementation declaration.
type Concrete struct{}

// Run implements Contract.
func (Concrete) Run() {}

// Value is a reference target.
var Value = 1
