# Testing

Each technique below is here because it catches a kind of bug the others miss. The commands run from the root of a checkout.

## Unit tests

Every applet has tests next to it that run it through `command.Execute` with an in-memory standard input and output. `make test` runs them with coverage; they read fixtures that `make pre_ut` writes. CI: `unit_test.yml`, on the supported Go versions and with the race detector.

## End-to-end scenarios

`e2e/atago/` holds about 1,500 [atago](https://github.com/nao1215/atago) scenarios that run the built binary through the applet names on an isolated `PATH`. `make e2e` runs them one at a time, because some scenarios signal processes by name (`killall`, `pkill`) and would stop a scenario running beside them. CI: `integration_test.yml`.

## Differential tests against GNU coreutils

`internal/applets/differential_test.go` generates text with [rapid](https://github.com/flyingmutant/rapid) (separators, tabs, digits, case, repeated and empty lines, a last line with or without its newline) and runs each applet and GNU coreutils on it in the C locale. The output and the exit status must be the same. rapid shrinks a failure to its smallest input and prints the seed. The test finds GNU under its plain name or under `gnu<name>` (Ubuntu 26.04 installs uutils under the plain names) and skips the cases where GNU is absent.

`cut -c`, `expand`, `unexpand`, `cat -A` and `od -c` are compared on ASCII input only: GNU counts bytes in the C locale where mimixbox counts characters, which is a choice about multibyte text rather than a bug.

When the test was added it found eight differences, each fixed with a test of its own: `base64` and `base32` wrote a newline for empty input and after `-w 0`; `fold` added a newline the input did not have and counted tabs, backspaces and carriage returns as one column; `nl` left a last line without its newline; `cat -E` marked a line end where there was no newline; `sort -n` misread keys such as `7-` and `+5`; `sort -k` rebuilt the key without its blanks; and `unexpand` replaced a lone space before a tab stop with a tab and expanded tabs it was not asked to convert.

`internal/applets/archival/lzopcomp/compat_test.go` compares the lzop applet with upstream `lzop` in both directions when it is installed.

## Fuzzing

Six fuzz targets cover the lzop decoder and its round trip, `chmod` modes, `cut` ranges and the escapes of `echo` and `printf`. CI: `fuzz.yml` searches with each target every night; `go test` runs their corpora on every pull request.

## Benchmarks

`bench/` measures start-up and a few applets end to end with [himorime](https://github.com/nao1215/himorime). On a pull request `bench.yml` builds the base and the head and measures them in alternating rounds on one runner, and fails when the head is slower or uses more memory beyond the tolerance of the suite. See bench/README.md.

## Mutation testing

[gomagi](https://github.com/nao1215/gomagi) changes one expression at a time and checks that a test fails. Every pull request that changes Go code mutates the packages below whole and the lines it changes elsewhere; every Sunday the packages below are mutated again (`mutation.yml`). Run them with `make pre_ut` and then `gomagi run --workers 4 ./internal/applets/textutils/tr` (`go install github.com/nao1215/gomagi/cmd/gomagi@latest`).

The score is killed / (killed + lived); mutants no test reaches are counted apart as not covered. The values below are the first gomagi run, on 2026-12-01, and a later run is compared with them rather than with a fixed threshold, since some surviving mutants change nothing observable. gomagi applies eleven kinds of mutant where gremlins v0.6.0, used before, applied five, so packages that gremlins scored at 100% now show survivors. A high score does not mean an applet agrees with GNU: `sort` scored 100% with gremlins on the day the differential test found two of its bugs.

<!-- mutation-scores:start -->
| Package | Killed | Lived | Not covered | Timed out | Score |
|---|---|---|---|---|---|
| `internal/hashsum` | 20 | 4 | 3 | 0 | 83.33% |
| `internal/lib` | 118 | 16 | 3 | 6 | 88.06% |
| `internal/textproc` | 78 | 13 | 0 | 3 | 85.71% |
| `internal/applets/archival/lzopcomp` | 68 | 6 | 1 | 2 | 91.89% |
| `internal/applets/shellutils/base64` | 31 | 14 | 0 | 4 | 68.89% |
| `internal/applets/shellutils/chmod` | 108 | 8 | 0 | 0 | 93.10% |
| `internal/applets/shellutils/cut` | 62 | 20 | 0 | 2 | 75.61% |
| `internal/applets/shellutils/echo` | 60 | 8 | 0 | 7 | 88.24% |
| `internal/applets/shellutils/printf` | 77 | 16 | 0 | 17 | 82.80% |
| `internal/applets/shellutils/sort` | 142 | 35 | 28 | 0 | 80.23% |
| `internal/applets/shellutils/uniq` | 30 | 2 | 0 | 0 | 93.75% |
| `internal/applets/textutils/cat` | 38 | 3 | 0 | 0 | 92.68% |
| `internal/applets/textutils/fold` | 25 | 7 | 0 | 6 | 78.12% |
| `internal/applets/textutils/nl` | 9 | 4 | 0 | 0 | 69.23% |
| `internal/applets/textutils/tr` | 105 | 41 | 1 | 9 | 71.92% |
| `internal/applets/textutils/unexpand` | 44 | 4 | 0 | 4 | 91.67% |
| `internal/applets/textutils/wc` | 30 | 4 | 0 | 0 | 88.24% |
| all | 1045 | 205 | 36 | 60 | 83.60% |
<!-- mutation-scores:end -->

The applets not listed are wiring around a library call or need root, a terminal or the network; their changed lines are mutated on every pull request.
