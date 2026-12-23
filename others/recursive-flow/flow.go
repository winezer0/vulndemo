package recursiveflow

// DirectEntry starts a terminating recursive call with an externally supplied value.
func DirectEntry(value string, remaining int) { Direct(value, remaining) }

// Direct forwards the value after a bounded number of recursive invocations.
func Direct(value string, remaining int) {
	if remaining > 0 {
		Direct(value, remaining-1)
		return
	}
	Sink(value)
}

// MutualEntry starts two functions that recursively call each other.
func MutualEntry(value string, remaining int) { First(value, remaining) }

// First exposes an exit from the first member of the recursive cycle.
func First(value string, remaining int) {
	if remaining > 0 {
		Second(value, remaining-1)
		return
	}
	Sink(value)
}

// Second exposes another exit without requiring a repeated visit to First.
func Second(value string, remaining int) {
	if remaining > 0 {
		First(value, remaining-1)
		return
	}
	Sink(value)
}

// PlainEntry provides a non-recursive performance and completeness control.
func PlainEntry(value string) { Sink(value) }

// Sink consumes a value without executing an external operation.
func Sink(value string) { _ = value }

// Unreachable is deliberately disconnected from the entry functions.
func Unreachable(value string) { _ = value }
