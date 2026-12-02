class Fake {
    fun getMethod(name: String): Fake { return this }
    fun invoke(value: Any) {}

    fun invokeSource(value: Fake) {
        value.getMethod("run").invoke(value)
    }

    fun invokeArgument(value: Unknown, other: Unknown) {
        value.invoke(other.getMethod("run"))
    }
}

class Unknown {
    fun getMethod(name: String): Any { return name }
    fun invoke(value: Any) {}
}
