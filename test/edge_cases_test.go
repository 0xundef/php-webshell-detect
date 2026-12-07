package test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0xundef/php-webshell-detect/internal/core"
)

func analyzeSource(t *testing.T, src string) core.AnalyzeItem {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "case.php")
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	conf := core.DetectConf{
		ContextPolicy: "k-callsite-2",
		LoopLimit:     100000,
		ConfigDir:     "../config/",
		Path:          path,
	}
	world, err := core.New(conf)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	item, err := world.AnalyzeSafe()
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	return item
}

// TestShortFunctionNamesDoNotCrash guards against the callback-builtin
// detection treating any short function name as call_user_func/array_map.
// "f" used to match via strings.Contains and panic while resolving "ls".
func TestShortFunctionNamesDoNotCrash(t *testing.T) {
	for _, name := range []string{"f", "call", "map", "user", "func", "ob", "start", "u"} {
		name := name
		t.Run(name, func(t *testing.T) {
			src := "<?php\nfunction " + name + "($c) {\n    system($c);\n}\n" + name + "(\"ls\");\n"
			item := analyzeSource(t, src)
			if item.HasAny() {
				t.Errorf("benign constant call to %q flagged: %+v", name, item)
			}
		})
	}
}

// TestCallbackBuiltinsStillDetected makes sure the exact-match fix keeps the
// real callback sinks working.
func TestCallbackBuiltinsStillDetected(t *testing.T) {
	cases := map[string]string{
		"call_user_func": "<?php\ncall_user_func('system', $_POST['c']);\n",
		"array_map":      "<?php\narray_map('assert', (array)$_REQUEST['op']);\n",
	}
	for name, src := range cases {
		name, src := name, src
		t.Run(name, func(t *testing.T) {
			item := analyzeSource(t, src)
			if !strings.Contains(item.Tags(), "SourceSink") {
				t.Errorf("expected SourceSink finding, got %q", item.Tags())
			}
		})
	}
}

// TestArrayAndForeachPropagation pins the array/loop modelling: array literals
// become element stores, foreach loads the iterated elements, and array
// accesses on object fields are lowered through a field load.
func TestArrayAndForeachPropagation(t *testing.T) {
	positives := map[string]string{
		"literal":          "<?php\n$a = ['x' => $_POST['c']];\nsystem($a['x']);\n",
		"nested":           "<?php\n$a = ['x' => ['y' => $_GET['c']]];\nsystem($a['x']['y']);\n",
		"store_then_load":  "<?php\n$a = [];\n$a['x'] = $_POST['c'];\nsystem($a['x']);\n",
		"append":           "<?php\n$a = [];\n$a[] = $_POST['c'];\nsystem($a[0]);\n",
		"foreach":          "<?php\nforeach ($_POST as $v) {\n    system($v);\n}\n",
		"foreach_literal":  "<?php\n$a = ['x' => $_POST['c']];\nforeach ($a as $v) {\n    system($v);\n}\n",
		"object_field_arr": "<?php\nclass C { public $items = []; }\n$c = new C();\n$c->items['x'] = $_POST['c'];\nsystem($c->items['x']);\n",
	}
	for name, src := range positives {
		name, src := name, src
		t.Run(name, func(t *testing.T) {
			item := analyzeSource(t, src)
			if !strings.Contains(item.Tags(), "SourceSink") {
				t.Errorf("expected SourceSink, got %q", item.Tags())
			}
		})
	}

	negatives := map[string]string{
		"literal_safe": "<?php\n$a = ['x' => 'ls'];\nsystem($a['x']);\n",
		"no_sink":      "<?php\n$a = ['x' => $_POST['c']];\necho $a['x'];\n",
		"field_safe":   "<?php\nclass C { public $items = ['x' => 'ls']; }\n$c = new C();\nsystem($c->items['x']);\n",
		"foreach_safe": "<?php\n$a = ['a', 'b'];\nforeach ($a as $v) {\n    system($v);\n}\n",
	}
	for name, src := range negatives {
		name, src := name, src
		t.Run("neg_"+name, func(t *testing.T) {
			item := analyzeSource(t, src)
			if item.HasAny() {
				t.Errorf("unexpected finding: %+v", item)
			}
		})
	}
}
