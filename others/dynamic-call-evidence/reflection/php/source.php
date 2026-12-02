<?php
namespace Example;

function call_user_func($callback, $value) {}

function invoke_source($callback) {
    call_user_func($callback, 'unrelated_symbol');
}
