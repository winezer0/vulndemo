class Fake {
    Fake GetMethod(string name) { return this; }
    void Invoke(object value, object arguments) {}

    void InvokeSource(Fake value) {
        value.GetMethod("run").Invoke(value, null);
    }

    void InvokeArgument(dynamic value, dynamic other) {
        value.Invoke(other.GetMethod("run"));
    }
}
