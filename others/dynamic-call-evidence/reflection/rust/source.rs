struct Loader;
struct Callable;

impl Loader {
    fn get(&self, name: &[u8]) -> Callable { Callable }
}

impl Callable {
    fn call(&self) {}
}

fn invoke_source(loader: Loader) {
    let value = loader.get(b"unrelated_symbol");
    value.call();
}
