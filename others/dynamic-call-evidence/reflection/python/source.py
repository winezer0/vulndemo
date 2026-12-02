def factory(obj, key):
    return obj

def invoke_factory(obj):
    factory(obj, 'unrelated')()

def invoke_shadowed(getattr, obj):
    getattr(obj, 'unrelated')()

def invoke_builtin(obj):
    getattr(obj, 'run')()

def invoke_unknown(obj, key):
    getattr(obj, key)()

def invoke_mapping(table):
    table['run']()

def invoke_key_expressions(table, flag):
    table['ru' + 'n']()
    table['run' if flag else 'stop']()
    table[f'run']()
    table['''run''']()
