package evidence

type Fake struct{}

func (Fake) MethodByName(name string) Fake { return Fake{} }
func (Fake) Call(value any)               {}

func invokeSource(value Fake) {
	value.MethodByName("Run").Call(nil)
}

func invokeArgument(value interface{ Call(any) }, other interface{ MethodByName(string) any }) {
	value.Call(other.MethodByName("Run"))
}
