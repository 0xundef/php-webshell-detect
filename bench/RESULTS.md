# PHP taint mechanism probes

This directory holds a small, deliberately minimal corpus used to compare **what
taint mechanisms an engine supports**, not how accurate it is in the field.

- 28 single-file fixtures: 22 positive (`01`-`12`, `17`-`26`) and 6 negative
  (`13`-`16`, `27`-`28`).
- The first group (`01`-`16`) isolates basic mechanisms; the second group
  (`17`-`28`) adds real-world webshell idioms and engine edge cases: local file
  inclusion, deserialization, file writes, callback sinks, `/e` regex
  evaluation, globals across functions, object aliasing, method returns,
  recursion, and attacker-controlled callee names.
- Detection is counted at **file level**: a fixture counts as detected when the
  engine reports at least one finding for it.

The fixtures are hand-written by the project authors to probe specific
capabilities. They are not a random sample of real webshells, and the labels are
intentional rather than independently annotated. Treat the numbers as a
capability checklist, not as a benchmark score.

## Corpus

| Fixture | Probes | Expected |
| --- | --- | --- |
| `01_direct.php` | `system($_POST)` | detect |
| `02_concat_dynamic.php` | function name built by concatenation (`$f = "sys"."tem"`) | detect |
| `03_interproc_arg.php` | tainted argument through a user function | detect |
| `04_interproc_ret.php` | tainted return value from a user function | detect |
| `05_class_field.php` | `$this->field` assigned from input and used in a method | detect |
| `06_foreach.php` | `foreach ($_POST as $v)` | detect |
| `07_ref_alias.php` | `$a = &$_GET['c']` | detect |
| `08_array_literal.php` | `['x' => $_POST['c']]` then `$a['x']` | detect |
| `09_call_user_func.php` | `call_user_func('system', ...)` | detect |
| `10_eval_base64.php` | `eval(base64_decode(...))` | detect |
| `11_sprintf.php` | `system(sprintf(...))` | detect |
| `12_trim_chain.php` | taint through `trim`/`stripslashes` | detect |
| `13_benign_const.php` | `system("ls -l")` | no finding |
| `14_benign_echo.php` | `echo htmlspecialchars($_GET)` (no sink) | no finding |
| `15_benign_const_arg.php` | constant argument to a user function | no finding |
| `16_benign_concat_const.php` | constant concatenation into a sink | no finding |
| `17_include_lfi.php` | `include($_GET['page'] . ".php")` | detect |
| `18_unserialize.php` | `unserialize($_COOKIE['profile'])` | detect |
| `19_file_write.php` | `file_put_contents($path, $_POST['content'])` | detect |
| `20_array_map_assert.php` | `array_map("assert", (array)$_REQUEST['op'])` | detect |
| `21_preg_replace_e.php` | `preg_replace("/e", $_POST['code'], ...)` | detect |
| `22_global_var.php` | `global $cmd` written outside a function that sinks it | detect |
| `23_object_alias.php` | `$b = $a; $b->cmd = taint; system($a->cmd)` | detect |
| `24_method_return.php` | `system($obj->pass($_POST['c']))` | detect |
| `25_recursion.php` | sink after a recursive call with a tainted argument | detect |
| `26_tainted_func_name.php` | attacker-controlled callee `$fn($_POST['arg'])` | detect |
| `27_benign_include.php` | `include("config.php")` (constant path) | no finding |
| `28_benign_dynamic_call.php` | `$fn = "strlen"; $fn("hello")` | no finding |

## Configuration

- **webshell-detect**: default configuration (`k-callsite-2`), current branch.
- **Semgrep**: Community Edition 1.186.0 with the generic taint rule in
  [`php-taint.yaml`](php-taint.yaml). Sources are `$_GET`, `$_POST`, `$_REQUEST`,
  `$_COOKIE`, `$_SERVER`, `$_FILES` and `file_get_contents("php://input")`.
  Sinks are `system`, `exec`, `shell_exec`, `passthru`, `popen`, `proc_open`,
  `eval`, `assert`, `create_function`, `call_user_func`, `call_user_func_array`,
  `include`, `require`, `unserialize`, `file_put_contents`,
  `array_map("assert", ...)` and `preg_replace` with the `/e` modifier. The rule
  has no sanitizers, so both engines are compared without sanitizer models.

## Results (2026-12-07)

| # | Fixture | webshell-detect | Semgrep |
| --- | --- | --- | --- |
| 01 | direct flow | ✅ `SourceSink` (high) | ✅ line 2 |
| 02 | dynamic function name | ✅ `DynamicFun` (medium) | ❌ |
| 03 | interprocedural argument | ✅ `SourceSink` (high) | ❌ |
| 04 | interprocedural return | ✅ `SourceSink` (high) | ❌ |
| 05 | object field | ✅ `SourceSink` (high) | ❌ |
| 06 | `foreach` over input | ✅ `SourceSink` (high) | ✅ line 3 |
| 07 | reference alias | ✅ `SourceSink` (high) | ✅ line 3 |
| 08 | array literal | ✅ `SourceSink` (high) | ✅ line 3 |
| 09 | callback sink | ✅ `SourceSink` (high) | ✅ line 2 |
| 10 | decode chain | ✅ `SourceSink,SuspiciousDecode` (high) | ✅ line 2 |
| 11 | `sprintf` argument | ✅ `SourceSink` (high) | ✅ line 2 |
| 12 | string-function chain | ✅ `SourceSink` (high) | ✅ line 4 |
| 13 | benign constant command | ✅ none | ✅ none |
| 14 | benign, no sink | ✅ none | ✅ none |
| 15 | benign constant argument | ✅ none | ✅ none |
| 16 | benign constant concatenation | ✅ none | ✅ none |
| 17 | local file inclusion | ❌ | ✅ line 2 |
| 18 | deserialization | ✅ `SourceSink` (high) | ✅ line 2 |
| 19 | file write | ✅ `SourceSink` (high) | ✅ line 2 |
| 20 | `array_map("assert", ...)` | ✅ `SourceSink` (high) | ✅ line 2 |
| 21 | `preg_replace` `/e` | ✅ `RegEval` (high) | ✅ line 2 |
| 22 | global across functions | ✅ `SourceSink` (high) | ❌ |
| 23 | object aliasing | ✅ `SourceSink` (high) | ❌ |
| 24 | method return | ✅ `SourceSink` (high) | ✅ line 8 |
| 25 | recursion | ✅ `SourceSink` (high) | ❌ |
| 26 | tainted callee name | ✅ `DynamicFun` (medium) | ❌ |
| 27 | benign constant include | ✅ none | ✅ none |
| 28 | benign dynamic call | ✅ none | ✅ none |

| Engine | Detected (of 22) | False positives (of 6) |
| --- | ---: | ---: |
| webshell-detect | **21** | **0** |
| Semgrep CE + generic rule | 14 | 0 |
| Semgrep CE + official `p/php` pack (reference) | 8 | 0 |

### Notes

- `17_include_lfi.php` is the only fixture where webshell-detect loses: its
  `mock.php` declares no `include`/`require` sink, so the flow is not reported.
  This is a mock-coverage gap, not an engine limitation.
- Semgrep's misses (`02`-`05`, `22`, `23`, `25`, `26`) are structural: OSS taint
  analysis is intraprocedural and does no alias analysis, so dynamic callees,
  call-site/return flows, object aliasing, globals and recursion are out of
  reach.
- Semgrep still catches `24_method_return.php` because it propagates taint from
  call arguments to the call result without analysing the callee body; that
  heuristic cannot see `03`/`04`, where the sink lives inside the callee.
- The reference rule was extended on 2026-12-07 with the new sink forms
  (`unserialize`, `file_put_contents`, `array_map("assert")`, `preg_replace`
  `/e`) so that fixtures `18`-`21` measure engine behaviour rather than rule
  coverage.
- Semgrep's official `p/php` pack scores lower because it ships fewer rules
  (`eval-use`/`exec-use` are not in the pack) and no `call_user_func` sink.
- The webshell-detect results include the fixes on this branch: `foreach`, array
  literals and object-held arrays are modelled, `sprintf` has a transfer mock,
  callback builtins are matched exactly, and recursion/global/method-return flows
  work as shown.

## Reproduce

```bash
make build                  # build output/webshell-detect
./bench/run.sh              # runs the probes; also uses semgrep when installed

# or run Semgrep manually
semgrep scan --config bench/php-taint.yaml --metrics off --json bench/php-taint/
```

## Caveats

- 28 hand-written fixtures, file-level scoring, no line-level ground truth, no
  independent annotation.
- The Semgrep side uses one small generic rule, not a tuned rule pack; the
  comparison reflects engines *as configured here*, not their ceilings.
- Several fixtures mirror capabilities advertised by webshell-detect, so the
  corpus is friendly to it by construction.
- Results are a point-in-time snapshot and will change as either engine evolves.