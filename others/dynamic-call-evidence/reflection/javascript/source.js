import * as api from './external';

function invoke_keys(table, key) {
    table['run']();
    table[key]();
    table['ru' + 'n']();
    table[' run ']();
    table['r\u0075n']();
}

function invoke_shadowed(api) {
    api['run']();
}

function invoke_imported() {
    api['run']();
}
