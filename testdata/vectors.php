<?php
// Usage: php vectors.php > php_vectors.json
mt_srand(7);
$parts = ['a', 'b"', '\\', '"', "'", ' ', '<', '>', '<b>', '</b>', '<!--', '-->', '<?', '?>', '<?xml', '!', '-', '=', '(', ')', '/', '%', '%2', '%20', '%zz', '%C3%A9', '+', 'é', '😀', ',', "\n", "\r", "\t", "\x08", "\x0c", "\x01", "\x7f", '1<2', '<!DOCTYPE', "\0"];
$out = [];
for ($i = 0; $i < 4000; $i++) {
    $text = '';
    for ($n = mt_rand(0, 9); $n > 0; $n--) $text .= $parts[mt_rand(0, count($parts) - 1)];
    $file = fopen('php://memory', 'r+');
    fputcsv($file, ['x', $text], ',', '"', '\\');
    rewind($file);
    // base64: the results can be invalid UTF-8.
    $out[] = array_map('base64_encode', [$text, strip_tags($text), urldecode($text), stream_get_contents($file), json_encode($text)]);
}
echo json_encode($out), "\n";
