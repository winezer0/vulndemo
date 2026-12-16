package facts

type Store struct{}

// Query is a project declaration with no SQL behavior.
func (*Store) Query(kind, scope, name, extra string) []string { return nil }
