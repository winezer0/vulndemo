package unrelated

var callback = func(value string) string { return value }

func Path(value string) string       { return value }
func systemText(value string) string { return value }
func sideEffect(value string)        {}
func side_effect(value string)       {}
func factory(flag bool) int          { return 0 }

type Other struct{}

func (Other) perform() {}

type Drift struct{}
type Engine struct{}

func (Engine) Drift() {}
func Build() Drift    { return Drift{} }
