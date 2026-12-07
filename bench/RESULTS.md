# PHP taint mechanism probes

This directory holds a small, deliberately minimal corpus used to compare **what
taint mechanisms an engine supports**, not how accurate it is in the field.

- 16 single-file fixtures: 12 positive (`01`–`12`) and 4 negative (`13`–`16`).
- Each fixture isolates one mechanism: direct flows, interprocedural argument and
  return flows, dynamic function names, object fields, arrays and `foreach`,
  decoding chains, callback sinks, and benign constants to check false positives.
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

## Configuration

- **webshell-detect**: default configuration (`k-callsite-2`), current branch.
- **Semgrep**: Community Edition 1.186.0 with the generic taint rule in
  [`php-taint.yaml`](php-taint.yaml). Sources are `$_GET`, `$_POST`, `$_REQUEST`,
  `$_COOKIE`, `$_SERVER`, `$_FILES` and `file_get_contents("php://input")`;
  sinks are `system`, `exec`, `shell_exec`, `passthru`, `popen`, `proc_open`,
  `eval`, `assert`, `create_function`, `call_user_func`, `call_user_func_array`,
  `include` and `require`. The rule has no sanitizers, so both engines are
  compared without sanitizer models.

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

| Engine | Detected (of 12) | False positives (of 4) |
| --- | ---: | ---: |
| webshell-detect | **12** | **0** |
| Semgrep CE + generic rule | 8 | 0 |

### Notes

- The Semgrep misses are structural: its OSS taint analysis is intraprocedural
  and does not do alias analysis, so interprocedural argument/return flows,
  dynamic function names and object-field flows are out of reach. The official
  `p/php` rule pack scores lower on this corpus (6/12) because it does not ship
  `eval-use`/`exec-use` or a `call_user_func` sink.
- The webshell-detect rows reflect the fixes on this branch: `foreach`, array
  literals and object-held arrays are modelled, `sprintf` has a transfer mock,
  and callback builtins are matched by exact name. Before those fixes the same
  corpus scored 9/12.
- Semgrep's `p/php` rules do model sanitizers (`escapeshellarg`,
  `escapeshellcmd`) while this generic rule and webshell-detect's mocks do not;
  a sanitizer-aware comparison needs a rule with `pattern-sanitizers`.

## Reproduce

```bash
make build                  # build output/webshell-detect
./bench/run.sh              # runs the probes; also uses semgrep when installed

# or run Semgrep manually
semgrep scan --config bench/php-taint.yaml --metrics off --json bench/php-taint/
```

## Caveats

- 16 hand-written fixtures, file-level scoring, no line-level ground truth, no
  independent annotation.
- The Semgrep side uses one small generic rule, not a tuned rule pack; the
  comparison reflects engines *as configured here*, not their ceilings.
- Several fixtures mirror capabilities advertised by webshell-detect, so the
  corpus is friendly to it by construction.
- Results are a point-in-time snapshot and will change as either engine evolves.