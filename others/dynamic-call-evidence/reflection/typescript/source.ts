import * as api from './external';

function invoke_keys(table: any, key: string) {
    table['run']();
    table[key]();
    table['ru' + 'n']();
    table[' run ']();
    table['r\u0075n']();
}

function invoke_shadowed(api: any) {
    api['run']();
}

function invoke_imported() {
    api['run']();
}
