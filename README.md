# Forge

[![CI](https://github.com/DanielMellen-University/Forge/actions/workflows/ci.yml/badge.svg)](https://github.com/DanielMellen-University/Forge/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Forge is a small build system written in Go. You describe a build as tasks in a `forge.build` file. Each task names its inputs, its outputs, and the commands that turn one into the other.

The interesting part is what Forge does with that list. It works out which tasks depend on which, runs independent tasks at the same time, and on the next build skips work whose inputs have not changed. Files are compared by content, not by modification time, so an edit saved in the same second as the last build is still noticed. If an output is deleted, Forge can restore it from a local cache instead of rerunning the task.

It is one Go program with no dependencies outside the standard library. The build file format is small on purpose: tasks, dependencies, inputs, outputs, commands, settings, and profiles. There is no scripting language in it, and commands run directly, without a shell.

## Demo

Building the hello example, running it, building again, and printing the dependency graph:

![Terminal session: forge version, check, build, run, rebuild with both tasks skipped, and graph](docs/demo.png)

This is real output from a clean checkout. The text is in [docs/demo-transcript.txt](docs/demo-transcript.txt), and [docs/make-demo.py](docs/make-demo.py) renders it into the image above.

## Quick start

Forge needs Go 1.24 or newer. Clone the repo and build it:

```sh
git clone https://github.com/DanielMellen-University/Forge.git
cd Forge
go build -o bin/forge ./cmd/forge
./bin/forge version
```

```
forge 1.0.0
```

Now check and build the hello example that ships in the repo:

```sh
./bin/forge check -f examples/hello/forge.build
./bin/forge build -f examples/hello/forge.build
./examples/hello/bin/hello
```

The check prints `examples/hello/forge.build: ok, 3 tasks`. The build runs a `generate` task, then compiles the program, and prints a short report of what ran. The program prints `hello from forge 0.1.0`.

Run the build a second time and both tasks are skipped, because nothing they read has changed:

```sh
./bin/forge build -f examples/hello/forge.build
```

On Windows, build `bin/forge.exe` instead and run the example as `.\examples\hello\bin\hello.exe`. To use Forge in your own project, copy the `forge` binary somewhere on your `PATH` and write a `forge.build` file in your project folder.

## Features

- Dependency graph built from `deps` and from inputs that match another task's outputs, with cycles reported before anything runs.
- Parallel runs of independent tasks, with `-j` to set the limit.
- Incremental builds based on file contents. Unchanged tasks are skipped, and the report says why each task ran or did not.
- A local output cache. Delete an output, rebuild, and Forge restores it if the inputs and commands still match. If the cached contents are damaged, Forge reruns the task and a successful rebuild repairs the entry on supported platforms.
- Input patterns: `src/*.go` for one folder, `src/**/*.go` for a folder and everything under it.
- Settings and per-task environment variables, overridable from the command line with `--set`.
- Named profiles such as debug and release, each with its own output folder, state, and cache keys.
- Watch mode that rebuilds when inputs or the build file change.
- Read-only views of a build: `check`, `list`, `order`, and `graph` in text, Graphviz DOT, or Mermaid form.
- Build reports in text or JSON.

## Limits

Forge is a small tool and it leaves some things out on purpose:

- Commands run directly, with no shell. Pipes, redirection, and shell variables do not work inside a `command`. Call a script if you need them.
- Forge trusts the build file. It does not sandbox commands, and a task can write outside its declared outputs. Only the declared outputs are tracked, cached, and restored.
- The cache is local to the project folder, in `.forge/`. There is no shared or remote cache, and no way to fetch prebuilt results from another machine.
- There is no package management, no downloading of tools, and no plugin system. A task command can call whatever is already installed.
- Paths in a build file are relative to that file, use `/` on every platform, and cannot point at a parent folder.
- Watch mode polls the file system. It is simple and portable, but it is not instant, and very large trees may want a longer `--poll` interval.
- CI covers Linux and Windows. Release candidates are prepared for Linux and Windows on amd64 only; no ARM64 build is claimed.

## Usage

```
forge <command> [options]

Commands:
  build      Build a task and the tasks it depends on
  check      Check the build file for errors
  list       List the tasks in the build file
  order      Show the order tasks would run in
  graph      Draw task dependencies without running tasks
  cache      Show or clear the output cache
  watch      Rebuild when inputs change
  help       Show this help
  version    Show the forge version
```

The [command and build-file reference](docs/REFERENCE.md) covers every command and option. Both `check` and `list` read `forge.build` in the current folder. Use `-f` to read another file.

```sh
forge check -f examples/hello/forge.build
```

```
examples/hello/forge.build: ok, 3 tasks
```

```sh
forge list -f examples/hello/forge.build
```

```
generate
  inputs: tools/gen/main.go, src/version.txt
  outputs: src/version_gen.go
  command: go run ./tools/gen
hello (default)
  deps: generate
  inputs: src/main.go, src/version_gen.go
  outputs: bin/hello
  command: go build -o bin/hello ./src
test
  deps: generate
  inputs: src/main.go, src/version_gen.go
  command: go test ./src
```

Errors name the file, line, and column:

```
forge.build:2:3: unknown task key "comand"
```

Exit codes are 0 on success, 1 when the build file cannot be read or has errors, and 2 for a usage error.

## Building

`forge build` builds the default task. `forge build <task>` builds a named task. Each task runs after the tasks it depends on, either through `deps` or because it reads a file that another task writes.

```sh
forge build -f examples/hello/forge.build
```

```
forge: running generate
  go run ./tools/gen
forge: running hello
  go build -o bin/hello ./src
build report for hello:
  generate: ran (no previous build recorded)
  hello: ran (no previous build recorded)
summary: 2 ran, 0 restored, 0 skipped, 0 failed, 0 not-run
forge: hello done
```

`forge order` prints the same order without running anything.

Independent tasks run at the same time. `-j` (or `--jobs`) sets how many may run at once; the default is one per CPU, up to 8. `-j 1` runs tasks strictly in dependency order, and `-j 0` means automatic. When a task fails, no new task starts, tasks already running finish, and the build reports the first failure.

```sh
forge build -j 4
```

If the tasks needed for a build depend on each other in a cycle, nothing runs and the cycle is reported:

```
forge.build: dependency cycle: app -> gen -> app
```

If a command fails, the build stops and names the task and the command.

### Draw the dependency graph

`forge graph` shows all tasks, including isolated tasks. Give it a task name to show only that task and its prerequisites. Use `-f` to select another build file.

```sh
forge graph -f examples/hello/forge.build
forge graph hello -f examples/hello/forge.build --format dot > dependencies.dot
forge graph --format mermaid -f examples/hello/forge.build > dependencies.mmd
```

The default text view lists prerequisites below each task. In [Graphviz DOT](https://graphviz.org/doc/info/lang.html) and [Mermaid](https://mermaid.js.org/syntax/flowchart.html), arrows point from the prerequisite to the dependent. Solid arrows come from explicit `deps`; dashed arrows show relationships inferred from declared inputs and outputs. Names and edges are sorted consistently across platforms. A cycle in the chosen drawing produces the same diagnostic as `forge order`, with no partial graph on standard output.

Drawing never runs commands or creates build state. It does not print matched file paths, command arguments, environment variables, or setting values. Forge writes source for the selected format and does not need Graphviz or Mermaid installed.

### Build profiles

Define a profile with an optional default task, project settings, and ordinary child-process environment bindings. Profile names use lowercase ASCII letters, digits, and hyphens, start with a letter, and cannot be `default` or a reserved device name.

```text
default app
setting flags = ""

profile debug {
    default app
    setting flags = "-gcflags=all=-N"
}

profile release {
    default app
    setting flags = "-trimpath"
    env BUILD_EDITION = release
}

task app {
    inputs = ["src/**/*.go"]
    outputs = ["{{out}}/app"]
    env GOFLAGS = setting flags
    command = ["go", "build", "-o", "{{out}}/app", "./src"]
}
```

```sh
forge build --profile debug
forge build --profile release
forge order --profile release
forge graph --profile release --format dot
forge watch --profile debug
```

The profile default chooses the root task and therefore its commands and dependencies; a positional task name overrides it. A profile setting overrides the build-file setting, and `--set NAME=VALUE` wins over both. Profile environment assignments replace matching task assignments; other task environment values are preserved.

In profile-aware build files, `{{out}}` expands literally in declared inputs, outputs, and individual command arguments. It becomes `forge-out/<profile>`, or `forge-out/default` when no profile is selected. A named profile's reachable tasks must declare their outputs under `{{out}}/`. Put generated-file inputs under that same token; broad inputs such as `**/*.go` are not allowed to pull in files from other profile artifact trees. An ordinary build may still use literal outputs outside this reserved root.

Named profiles keep separate incremental state and cache keys. Artifacts and cache restores use the selected output tree so debug and release results can coexist. Declared output paths with filesystem link aliases are rejected on supported platforms. Forge does not sandbox commands; trusted tasks must create parent directories as needed and honor their declared output paths, including for any side effects.

### Incremental builds

After a successful build, running `forge build` again skips tasks that are up to date:

```
forge: generate is up to date
forge: hello is up to date
build report for hello:
  generate: skipped (up to date)
  hello: skipped (up to date)
summary: 0 ran, 0 restored, 2 skipped, 0 failed, 0 not-run
forge: hello done
```

Forge records each task after it runs successfully in `.forge/state.json`, next to the build file. Add `.forge/` to your `.gitignore`. A task runs again when any of these is true:

- it has not run successfully before
- its commands or configured task environment changed
- its list of inputs changed, or an input's contents changed
- its list of outputs changed, or an output is missing or its contents changed
- a task it depends on ran in this build

Files are compared by their contents, not by modification time.

### Output cache

When a task runs, forge stores its outputs in `.forge/cache` under a content key made from the task name, its commands, its configured environment, the contents of its inputs, and its declared output paths. If the outputs are later deleted, or the build state is lost, but the key still matches, forge restores the outputs instead of running the task:

```
forge: hello restored from cache
build report for hello:
  generate: skipped (up to date)
  hello: restored from cache (output missing: bin/hello)
summary: 0 ran, 1 restored, 1 skipped, 0 failed, 0 not-run
forge: hello done
```

A changed input or command gives a different key, so the task reruns and stores a fresh entry. Restoring counts as up to date for tasks that depend on it. Use `--no-cache` to bypass the cache for one build, `forge cache` to see how much it holds, and `forge cache clear` to empty it. The cache assumes a task's declared outputs capture everything it produces; a task with side effects beyond its outputs should not rely on being restored. A task with no outputs is skipped while its inputs and commands are unchanged, and a task with no inputs is skipped while its outputs and commands are unchanged. If the state file is missing or damaged, Forge treats needed tasks as out of date. It can still restore matching cache entries and records fresh state for successful runs and restores. [DESIGN.md](DESIGN.md) lists the exact rules.


### What Forge records

Everything Forge remembers lives in a `.forge/` folder next to the build file. Add it to your `.gitignore`.

| Path | Contents |
| --- | --- |
| `.forge/state.json` | For each task, hashes of its commands and configured environment, its input contents, and its output contents after the last successful run. |
| `.forge/cache/` | Copies of declared outputs, keyed by task name, commands, environment, input contents, and output paths. |

Raw environment values are not stored in either place; only their hashes are. Deleting `.forge/` is safe. The next build treats tasks as out of date and starts recording again, though it also loses the cache.

### Build report

After every build, forge prints a report listing each task it needed, in dependency order, as `ran`, `restored from cache`, `skipped`, `failed`, or `not-run`, with the reason. A task that ran or was restored shows why it was out of date, such as `input changed: src/main.go` or `dependency rebuilt: generate`. A failed task shows its failing command and exit status, and tasks left behind by a failure are `not-run` with the dependency that stopped them. A summary line counts each outcome. The report prints on failure too, before the error line.

The text report goes to standard error with the other progress lines. `--report` chooses the form:

```sh
forge build                 # text report (default)
forge build --report=json   # JSON report on standard output
forge build --report=none   # no report
```

The JSON form has `target`, a `tasks` list (each with `task`, `status`, `reason`, and `durationMs`, plus `command`, `exitStatus`, and `error` for a failed task), and a `summary` of outcome counts. Command output still goes to standard output, so a script that needs clean JSON should keep task commands quiet.

| Status | Meaning |
| --- | --- |
| `ran` | The task was out of date and its commands ran. |
| `restored` | The task was out of date, but its outputs came back from the cache. |
| `skipped` | The task was already up to date. |
| `failed` | A command failed or could not start. The report names the command and exit status. |
| `not-run` | The build stopped after a failure before this task started. |

## Watch mode

Run the build once and keep checking its inputs until you press Ctrl+C:

```sh
forge watch
forge watch app -f path/to/forge.build -j 2
```

Watch mode uses the same incremental build as `forge build`.
It checks the selected task and its dependencies, including wildcard
matches that appear or disappear. The build file is watched too, so you can
edit a task or fix a configuration error without restarting. Forge reports
build failures and tries again when an input or the build file changes.

Forge scans every 250 ms and waits for a 200 ms quiet period before a
rebuild. Multiple writes from a single save coalesce when they fall
within that period. Use `--poll 1s` for larger trees or `--debounce 500ms`
for slower generators. The quiet period starts when a change is observed.
Declared outputs of the tasks being watched are not watched as sources;
this avoids rebuilding in response to Forge's own generated files.

| Option | Default | Meaning |
| --- | --- | --- |
| `--poll` | `250ms` | How often Forge checks for changes. |
| `--debounce` | `200ms` | How long inputs must stay quiet before a rebuild starts. |
| `-j` | one per CPU, up to 8 | How many independent tasks may run at once. |


## Build files

```
# Build the hello program.
default hello

task generate {
    inputs = ["tools/gen/main.go", "src/version.txt"]
    outputs = ["src/version_gen.go"]
    command = ["go", "run", "./tools/gen"]
}

task hello {
    deps = [generate]
    inputs = ["src/main.go", "src/version_gen.go"]
    outputs = ["bin/hello"]
    command = ["go", "build", "-o", "bin/hello", "./src"]
}
```

- `default` names the task built when none is given.
- `deps` lists tasks that must finish first.
- `inputs` and `outputs` are paths relative to the build file, written with `/` on every platform.
- `command` is a program and its arguments. Repeat it to run several commands in order.

| Field | Meaning |
| --- | --- |
| `deps` | Tasks that must finish first. |
| `inputs` | Files the task reads. Patterns are allowed. A matching output from another task also makes that task a dependency. |
| `outputs` | Files the task owns and produces. Each output has one producer. |
| `command` | A program and its arguments, run from the build file folder. Repeat for several commands. |
| `env` | A value for the task's child environment, either literal or bound to a setting. |

A task with no `command` is allowed. It just groups its dependencies, which is handy for a single `all` or `ci` target.


### Environment and settings

Use a literal task environment value or bind an environment variable to a named setting:

```
setting mode = release
default app

task app {
    env APP_MODE = setting mode default debug
    env APP_STYLE = "plain"
    command = ["go", "run", "./app"]
}
```

Both `forge build` and `forge watch` accept repeatable `--set NAME=VALUE`
options. For example, `forge build app --set mode=test` passes
`APP_MODE=test` to the app. The last override for a name wins. `--set mode=`
explicitly sets an empty value.

Precedence is **CLI override → profile setting → build-file setting → task fallback**. In the
example, the app gets `release` without an override; remove the setting
declaration to use `debug`. An override must name a declared setting or a
setting referenced by a task with a fallback. Literal assignments like
`APP_STYLE` are not overridden through `--set`.

The environment is inherited from Forge, with the task's explicit
assignments applied only to its child processes. Settings are not exported
by themselves, and values are neither shell-expanded nor interpolated into
commands. The parent process's `PATH` is used to find the command; an
assigned `PATH` affects the child after it starts.

Only a task's effective configured environment affects its rebuild and
cache keys. Unused settings and ordinary inherited environment are not
tracked. Forge does not print the assignments or store their raw values in
state or cache metadata, but tasks can print them or write them into
cacheable outputs. Do not put secrets in committed build files, shell
history, or generated artifacts.

Try the runnable [settings example](examples/settings):

```sh
forge build -f examples/settings/forge.build --set greeting=Hello
```

This writes `Hello, Forge!` to `examples/settings/bin/message.txt`.

### Input file patterns

Quote file patterns in `inputs`: `inputs = ["src/*.go", "assets/**/*.json"]`.
`*` matches within one path segment, and a whole `**` segment matches
zero or more directories. Matching is case-sensitive on Linux and Windows.
Use `/` separators regardless of platform. Brace groups, brackets, and `?`
are not wildcards.

A pattern matches regular files, not directories or symbolic links. A
pattern with no matches contributes no inputs; literal missing paths keep
their existing behavior. Wildcard scans ignore Forge's own root `.forge/`
state. If a matching file is added, removed, or edited, the next build
reruns the task. A pattern can also depend on another task's declared
output, even before that file exists.

| Pattern | Matches |
| --- | --- |
| `src/*.go` | Go files directly in `src/` |
| `src/**/*.go` | Go files in `src/` and in folders under it |
| `assets/**/*.json` | JSON files anywhere under `assets/` |
| `src/main.go` | That one file, literally |


## Architecture

```mermaid
flowchart TD
    buildfile["forge.build"] --> parser["internal/buildfile<br/>lexer, parser, validation, patterns, profiles"]
    parser --> depgraph["internal/graph<br/>dependencies, run order, cycles, drawing"]
    cli["cmd/forge and internal/cli<br/>commands and exit codes"] --> parser
    cli --> depgraph
    cli --> runner["internal/run<br/>parallel task runner"]
    depgraph --> runner
    runner --> state["internal/state<br/>content hashes, .forge/state.json"]
    runner --> cache["internal/cache<br/>output cache in .forge/cache"]
    cli --> watch["internal/watch<br/>polling rebuild loop"]
    watch --> runner
    cli --> version["internal/version"]
    pack["cmd/forgepack and internal/releaseprep<br/>local release candidates"] --> version
```

A build goes through the same stages every time. The build file is parsed and checked, the dependency graph decides which tasks are needed and in what order, and the runner compares content hashes against the saved state before it runs anything. Watch mode is a polling loop around that same runner, not a second build engine.

### Packages

| Package | Job |
| --- | --- |
| `cmd/forge` | Program entry point. Hands the arguments to the CLI and exits with its code. |
| `internal/cli` | Command parsing, the commands themselves, and exit codes. |
| `internal/buildfile` | Lexer, parser, validation, path and pattern rules, settings, and profiles. |
| `internal/graph` | Dependency graph, deterministic run order, cycle reports, and graph drawing. |
| `internal/run` | Runs needed tasks in parallel and decides what is up to date. |
| `internal/state` | Content hashes and the saved build state in `.forge/state.json`. |
| `internal/cache` | Stores and restores task outputs under `.forge/cache`. |
| `internal/watch` | Polls inputs and the build file, then rebuilds through the runner. |
| `internal/releaseprep` | Builds and checks local release candidate archives. |
| `cmd/forgepack` | Command line front end for the release packager. |
| `internal/version` | The version string embedded in the binary. |

### How a build runs

1. Forge reads `forge.build` and checks it. A bad file stops here, with the file, line, and column of the problem.
2. It builds the dependency graph from `deps` and from inputs that match declared outputs. A cycle among the needed tasks stops the build before anything runs.
3. It picks the tasks the target needs, in dependency order. Tasks outside that set are ignored, including a cycle elsewhere in the file.
4. As each task becomes ready, Forge hashes its inputs, commands, and configured environment, and compares them with `.forge/state.json`.
5. Up-to-date tasks are skipped. Out-of-date tasks first try the output cache, and run only on a cache miss.
6. Independent tasks run at the same time, up to the `-j` limit. If one fails, no new task starts.
7. Forge records each successful task, then prints the build report.

## Examples

Three runnable examples ship in the repo:

| Example | Shows | Try it |
| --- | --- | --- |
| [examples/hello](examples/hello) | A generate step feeding a compile step, plus a test task | `./bin/forge build -f examples/hello/forge.build` |
| [examples/pipeline](examples/pipeline) | Parallel tasks, input patterns, profiles, cache restore, and watch mode | See [examples/pipeline/README.md](examples/pipeline/README.md) |
| [examples/settings](examples/settings) | Settings passed into a task environment, with a `--set` override | `./bin/forge build -f examples/settings/forge.build --set greeting=Hello` |

The pipeline example writes into its own folder, so copy it somewhere scratch before editing its sample files.

## Status

The source version is 1.0.0, and `forge version` reports it. That is the version in this tree; it does not by itself mean a GitHub release has been published. [docs/RELEASING.md](docs/RELEASING.md) describes how release candidates are prepared and checked before anyone publishes them.

## Troubleshooting

- **A task runs on every build.** Check that it actually creates every file listed in `outputs`. An output that is still missing after the task runs makes the task out of date again next time. The build report gives the reason, such as `output missing: bin/app`.
- **A change did not trigger a rebuild.** Forge compares contents, so rewriting a file with identical contents is not a change. Also check the file is really in `inputs`, directly or through a pattern.
- **`dependency cycle: a -> b -> a`.** The named tasks depend on each other, through `deps`, through inputs that match outputs, or both. `forge graph` shows the edges. Nothing runs until the cycle is gone.
- **The state file is damaged.** Forge warns, starts from an empty state, and rebuilds. Matching cache entries can still be restored.
- **The cache is taking space.** `forge cache` reports its size and `forge cache clear` empties it. Clearing it does not delete built outputs.
- **A command cannot be found.** Commands run without a shell, using the `PATH` Forge inherited. Use a program name on that `PATH`, or a path relative to the build file.

## Questions

**Why compare contents instead of modification times?**
Timestamps are easy to fool: a file edited in the same second as the last build, a checkout that rewrites times, or a clock that moves. Hashing the contents costs a read of each input and gives a straight answer about whether anything actually changed.

**Why is there no shell in commands?**
A command is a program plus arguments, the same on Linux and Windows. That keeps quoting rules out of the build file and makes the command hash exact. If a task needs a pipeline, it can call a script checked into the project.

**Can Forge build a project that is not written in Go?**
Yes. Forge itself is written in Go, but a task command can be any program: a compiler, a code generator, a test runner, or a script. The examples use Go because they ship with the repo.

**Where does Forge keep its files?**
In `.forge/` next to the build file: `state.json` for the incremental record and `cache/` for stored outputs. Nothing is written outside the project folder.

## Documentation

- [docs/README.md](docs/README.md) indexes the rest of the documentation.
- [docs/REFERENCE.md](docs/REFERENCE.md) covers every command, option, and build-file declaration.
- [DESIGN.md](DESIGN.md) explains the graph, incremental, cache, profile, and watch rules in detail.
- [CHANGELOG.md](CHANGELOG.md) lists what each version contains.

## Development

```sh
gofmt -l .
go vet ./...
go test ./...
(cd examples/pipeline && go test ./...)
```

CI runs the same checks on Linux and Windows, then builds Forge, builds the hello example with it, checks that a dependency cycle is reported, and runs `check` and `list` on the example. A change is ready when those pass on the exact commit being merged.

## License

Forge is released under the MIT license. See [LICENSE](LICENSE) for the full text.
