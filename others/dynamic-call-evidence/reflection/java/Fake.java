class Fake {
    Fake getMethod(String name) { return this; }
    void invoke(Object value) {}

    void invokeSource(Fake value) {
        value.getMethod("run").invoke(value);
    }

    void invokeArgument(Unknown value, Unknown other) {
        value.invoke(other.getMethod("run"));
    }
}

class Unknown {
    Object getMethod(String name) { return null; }
    void invoke(Object value) {}
}
