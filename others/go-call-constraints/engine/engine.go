package engine

import "example.com/callconstraints/facts"

type Engine struct{ store *facts.Store }

// Store returns a receiver owned by another package.
func (e *Engine) Store() *facts.Store { return e.store }
