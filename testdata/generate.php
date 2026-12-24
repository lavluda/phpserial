<?php

// Writes php_vectors.json: hexadecimal serialize() output beside the JSON of the value.
$values = [
    null, true, false, 0, -3, PHP_INT_MAX, PHP_INT_MIN,
    0.0, -0.0, 1.0, 1.5, -2.25, 0.1, 1 / 3, 0.0001, 0.00001, 1.5e-7, 1e15, 1e16, 1e17, 1.0e+25, 1.2345678901234567e+30, PHP_FLOAT_MAX, PHP_FLOAT_MIN,
    '', 'plain', "h\u{e9}\"llo", "a;b:{}\0c", '12',
    [], ['a', 2, null], range(0, 11), [3 => 'x'], [1 => 'b', 0 => 'a'], ['7' => 'seven', '07' => 'text', '-4' => 1],
    ['id' => 5, 'list' => [true, [1.5]], 'name' => 'Ada'],
];
$out = [];
foreach ($values as $value) {
    $out[] = ['serialized' => bin2hex(serialize($value)), 'json' => json_encode($value, JSON_PRESERVE_ZERO_FRACTION | JSON_THROW_ON_ERROR)];
}
echo json_encode($out, JSON_PRETTY_PRINT), "\n";
