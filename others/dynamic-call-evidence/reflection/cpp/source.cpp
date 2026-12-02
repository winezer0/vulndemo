void *dlsym(void *handle, const char *name) { return handle; }
void consume(void *value) {}

void invoke_source(void *handle) {
    dlsym(handle, "unrelated");
}

void invoke_argument(void *handle) {
    consume(dlsym(handle, "unrelated"));
}

void invoke_lookup(void *handle) {
    GetProcAddress(handle, /* symbol */ "run");
}

void invoke_unknown(void *handle, const char *key) {
    GetProcAddress(handle, key);
}
