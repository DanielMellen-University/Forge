# Forge design

## Build file format

A project is described by a file named `forge.build` in its root folder. The file is UTF-8 text. A byte order mark at the start is ignored, and both LF and CRLF line endings are accepted.

### Lexical rules

- `#` starts a comment that runs to the end of the line.
- Whitespace outside strings and comments is ignored, except that a newline ends a statement.
- An identifier starts with a letter or `_` and continues with letters, digits, `_`, `-`, or `.`. Task names and keys are identifiers.
- A string is written in double quotes. The escapes `\"`, `\\`, `\n`, and `\t` are supported. A string cannot span lines.
- Values are strings or identifiers. An identifier used as a value stands for its own text, so `deps = [gen]` and `deps = ["gen"]` mean the same thing.

### Grammar

```
file       = { newline | statement } ;
statement  = default | setting | task | profile ;
default    = "default" value newline ;
setting    = "setting" settingName "=" value newline ;
task       = "task" identifier "{" { newline | field } "}" newline ;
profile    = "profile" profileName "{" { newline | profileField } "}" newline ;
profileField = ( "default" value | "setting" settingName "=" value | "env" envName "=" envValue ) ( newline | before "}" ) ;
field      = ( key "=" list | "env" envName "=" envValue ) ( newline | before "}" ) ;
envValue   = value | "setting" settingName [ "default" value ] ;
key        = "deps" | "inputs" | "outputs" | "command" ;
list       = "[" [ value { ( "," | newline ) value } [ "," ] ] "]" ;
```

Lists may span lines, items may be separated by commas or newlines, and a trailing comma is allowed.

### Meaning

| Item | Meaning |
| --- | --- |
| `default name` | The task built when no task is named. Optional, at most once. |
| `setting name = value` | Declares a project setting; its name is case-sensitive. |
| `profile name { ... }` | Selects a configuration with its own default, settings, or child environment. |
| `task name { ... }` | Declares a task. Names are unique within a file. |
| `deps = [...]` | Tasks that must finish before this one starts. |
| `inputs = [...]` | Files the task reads. |
| `outputs = [...]` | Files the task writes. Each output belongs to at most one task. |
| `env NAME = value` | Assigns a task-local environment variable. A setting reference can use a fallback. |
| `command = [...]` | One command as an argument list. May be repeated; commands run in order. |

A task with no commands is allowed. It can group other tasks through `deps`.

Commands are argument lists, not shell lines. Forge will start the program directly, so a build file behaves the same on Linux and Windows and needs no quoting rules for a shell.

### Setting resolution

Setting names use ASCII letters, digits, underscores, periods and
hyphens, and start with a letter or underscore. Task environment names
use only ASCII letters, digits and underscores and must also start with
a letter or underscore. Environment names within a task are unique
case-insensitively for consistent builds on Windows and Linux.

In an environment assignment, bare `setting` starts a reference;
quote it to assign that word literally. A reference may use a declaration
later in the file, or it must have a `default`. Values may be empty,
but not contain NUL. CLI overrides take precedence over selected profile settings, then top-level declarations, and then the individual binding's fallback. Undefined
CLI names are errors. Resolution happens before executing the build;
only explicitly bound settings affect a task. Task assignments overlay
the normal inherited environment without modifying it for other tasks.

### Profile plans

A profile is selected before choosing the target and building the graph. Its optional default and environment/settings overlays do not mutate the parsed base file. A positional task still wins over that default. Profile roots are distinct portable `forge-out/NAME` directories. The `{{out}}` token expands literally in declared inputs/outputs and direct argument strings. Broad wildcards ignore generated profile trees; explicitly scoped input patterns still work. For named profiles, reachable declared outputs must lie within that profile's artifact tree, and named profiles partition build state and cache keys. Task programs are trusted, not sandboxed.

### Paths

Inputs and outputs are paths relative to the folder that holds the build file, and always use `/` as the separator. Absolute paths, drive letters, backslashes, and `..` elements are rejected. `.` elements, repeated slashes, and a trailing slash are ignored when paths are compared, so `./bin/app` and `bin/app` name the same file.

### Input patterns

Only `inputs` interpret wildcard characters. `*` matches zero or more
characters within a single slash-delimited segment. A segment equal to
`**` matches zero or more directory levels; a terminal `**` matches
regular files beneath the preceding directory (not the directory itself).
Recursive stars embedded in a segment are rejected. Other characters
are literal; matching is case sensitive. All pattern paths follow the
same relative path rules as literal inputs.

Graph construction matches patterns against declared output paths
without consulting the file system. Matching outputs imply dependencies
in build file and output order. An explicit dependency still wins over
an inferred one, and a task cannot infer a dependency on itself.

After those producers finish, Forge expands a task's patterns relative
to the build file's folder. Expansion does not follow symbolic links
or select non-regular files or the root `.forge` state directory.
Paths are cleaned, deduplicated, and sorted before content hashing.
No matches means an empty contribution; unreadable directories report
a build error with the pattern's location rather than silently looking
empty. Literal inputs, including missing ones, are unchanged.

### Errors

Every build file error names its location as `file:line:column`, with columns counted in characters:

```
forge.build:4:3: unknown task key "comand"
```

Syntax errors stop at the first problem. Validation runs after a successful parse and reports every problem it finds, in file order. Checks:

- a task name defined twice
- `default` naming a task that does not exist
- a dependency on a task that does not exist, or listed twice
- an input or output path that breaks the path rules
- an output listed twice, or claimed by two tasks
- a command whose program name is empty
- duplicate or invalid setting and environment names, invalid references, and NUL values

### Reserved for later items

These names are not accepted yet, and adding them later does not change existing files:

- A `settings` block or top level keys for options such as the concurrency limit.
- A task key naming the working folder for its commands, if needed.

Dependencies between tasks come from `deps` and from an input of one task matching an output of another. Both feed the dependency graph.

## Packages

- `cmd/forge`: program entry point.
- `internal/cli`: command line parsing, commands, and exit codes. Exit codes are 0 on success, 1 when a build file cannot be read or is invalid, and 2 for usage errors.
- `internal/buildfile`: lexer, parser, syntax tree, validation, and path rules.
- `internal/graph`: dependency graph, run order, and cycle reporting.
- `internal/run`: runs task commands and decides which tasks are up to date.
- `internal/state`: file and execution hashes, and the saved build state in `.forge/state.json`.
- `internal/cache`: the output cache in `.forge/cache`, keyed by execution and input contents.

## Dependency graph

The graph has one node per task. An edge from a task to a dependency means the dependency runs first. Edges come from two places:

- Each name in `deps`.
- Each literal input or input pattern that matches an output of another task, compared after `CleanPath`. A task that lists its own output as an input gets no edge to itself.

When the same dependency is both written in `deps` and implied by an input, it is kept once, as the explicit one.

### Run order

`Order` sorts all tasks with Kahn's algorithm. Among tasks whose dependencies have all been placed, the one declared first in the build file goes next, so the order is deterministic and the same on every platform.

`Needed` returns one target and the tasks it depends on, directly or through other tasks, in the same order. `forge build` and `forge order` use it, so a cycle somewhere else in the file does not stop a target that does not depend on it.

### Cycles

If some tasks cannot be ordered, the tasks left over are part of a cycle or depend on one. A depth first search over them finds a cycle and reports it as the tasks along it, starting and ending with the same task:

```
forge.build: dependency cycle: app -> gen -> app
```

Nothing runs when the tasks needed for a build contain a cycle.

## Running tasks

`forge build [task]` builds the named task, or the default task when none is named. It runs the needed tasks in dependency order. For each task it starts every command in order, directly, without a shell, in the folder that holds the build file. Progress lines go to standard error, and command output goes to standard output and standard error unchanged.

The build stops at the first command that fails or cannot be started. The error names the task, the command, and the exit status, and `forge` exits with 1.

`forge order [task]` prints the same order without running anything. With no task and no default, it prints the order of every task.

## Incremental builds

`forge build` keeps a record of earlier successful runs in `.forge/state.json`, in the folder that holds the build file. The folder is created on the first build and should be ignored by version control.

### State file

```json
{
  "version": 1,
  "tasks": {
    "generate": {
      "commands": "8c30...",
      "inputs": { "src/version.txt": "e9dd...", "tools/gen/main.go": "6b3a..." },
      "outputs": { "src/version_gen.go": "276a..." }
    }
  }
}
```

- `commands` is a SHA-256 of the task's commands in order, with each argument stored with its length so different argument splits never collide.
- `inputs` maps each literal input or expanded file to the SHA-256 of its contents as they were just before the run.
- `outputs` maps each declared output to the SHA-256 of its contents just after the run.

Paths are stored cleaned and with `/` separators, so `./src/main.go` and `src/main.go` are the same entry and a state file means the same thing on Linux and Windows. Only contents are hashed, never modification times, so an edit made in the same second as the last build is still detected. A file that does not exist is recorded as `"missing"`. A declared input or output that is a directory is an error.

The state is written to a temporary file in `.forge` and renamed into place after each task that runs successfully, so an interrupted build keeps the records of the tasks that finished. A task that fails is not recorded, and runs again next time.

If the state file is missing, the build starts with an empty state. If it cannot be read, is not valid JSON, or has another version, `forge` prints a warning, starts with an empty state, and writes a new file, so a damaged state only costs one full rebuild.

### Skip and rebuild rules

The needed tasks are checked in run order. A task is up to date, and skipped, only when none of the following is true. Otherwise it runs. The checks are made in this order, and the first one that matches gives the reason:

1. There is no saved record for the task.
2. The task's command arguments or effective configured environment differ from the saved execution hash.
3. The set of resolved input paths differs from the saved set.
4. A literal input is missing now but was present after the last run, or a file’s contents differ from the saved hash.
5. The set of declared outputs differs from the saved set.
6. A declared output is missing now, or its contents differ from the saved hash.
7. A dependency of the task, through `deps` or through an input it produces, ran in this build.

The consequences for special cases:

- A task with no outputs is skipped while its commands, inputs, and dependencies are unchanged. Its outputs are never checked.
- A task with no inputs is skipped while its commands and outputs are unchanged and no dependency ran.
- A task with neither inputs nor outputs runs once and is skipped afterwards until its commands change or a dependency runs.
- A task with no commands follows the same rules. A grouping task with `deps` only runs again when one of its dependencies runs.
- A declared input that is missing both now and at the last run has not changed, so it does not force a rebuild.
- A declared output that the task does not create is missing after every run, so the task runs every time.
- A dependency that was skipped does not make a task run. Adding a new `deps` entry therefore rebuilds the task only if the new dependency runs.

Skipped tasks print `forge: <task> is up to date` instead of `forge: running <task>`. The reason for each decision is shown in the build report; see the build report section.

### Later items

- Parallel runs check and run independent tasks at the same time, up to a concurrency limit. One coordinator goroutine owns the state file and the ready queue; task goroutines only run commands. See the parallel runs section.
- The output cache keys stored outputs by the same input and execution hashes, and restores outputs that were deleted instead of rebuilding them. See the output cache section.
- Input patterns expand to file lists before hashing, and the saved input set includes every matched file.

## Parallel runs

`forge build` runs independent tasks at the same time. The concurrency limit comes from `-j`/`--jobs`; zero means automatic, one task per CPU up to 8, and one means strictly sequential. A task becomes ready when every task it depends on has finished, whether it ran or was skipped as up to date. Among ready tasks, the one declared first in the build file starts first, so start order is deterministic even though finish order is not.

One coordinator goroutine owns the ready queue, the set of tasks that ran, and the saved state. It checks whether a ready task is up to date, then either skips it or starts it in its own goroutine. Because the check happens only after dependencies finish, inputs produced by a dependency are hashed as the dependency left them. State is saved by the coordinator as each task finishes, so parallel tasks never write the state file at the same time.

Progress lines and command output go through one locked writer, so a line from one task never interleaves with output from another inside a single write.

When a task fails, no new task starts. Tasks already running are allowed to finish and are recorded if they succeed; their dependents and everything not yet started do not run. The build returns the first failure, and the list of tasks that ran is reported in dependency order, not finish order.

## Output cache

After a task runs successfully, forge copies its declared outputs into `.forge/cache/<key>/`, with a `manifest.json` naming each output, its content hash, and its permission bits. The key is a SHA-256 over the task name, the execution hash, every input path and content hash, the declared output paths, and any extra strings for future build dimensions. The execution hash includes sorted, length-framed effective environment assignments after the command arguments, but state and manifest files do not store the raw values. Tasks with no configured environment keep the same digest as earlier versions. Entries are staged with hashes of the copied bytes, then renamed into place. On Linux, Windows, macOS and supported BSD platforms, builds that use the same cache key coordinate through OS file locks outside the cache folder. The first healthy entry wins. A confirmed damaged directory is moved aside only after the new entry is complete; the replacement is published with a separate rename so neither a failure nor another reader can see a partly written entry. A lock is released when its process exits. On platforms without a repair lock, Forge keeps its previous read and first-store behavior and reports that it cannot replace a damaged entry.

On a build, a task that is not up to date first tries the cache. A hit restores each output through a temporary file in its own folder, records the task in the state file, and counts as up to date for dependents, so deleting an output and rebuilding does not rerun the tasks downstream of it. When ordinary file permissions or a read-only volume prevent creating or opening writable lock storage, Forge can still read a valid old entry. It stages every output outside the cache state and verifies each staged copy against one manifest before publishing any. A corrupt or changing source is a miss, and this path never repairs the cache. Unsafe paths and unrelated lock errors are not grounds for a lock-free read. Cache path checks assume a stable project directory; they are not a sandbox against external directory changes. A miss, including malformed or unsupported metadata and missing or damaged blobs, runs the task as usual. When that task succeeds, Forge replaces the damaged entry; a subsequent build can restore the rebuilt output. If saving the replacement fails, Forge reports the cache error without treating a successful task as failed. A task whose outputs are already on disk backfills a missing cache entry while it is skipped, so clearing the cache does not force a rerun to refill it.

Tasks with no outputs are never cached, and a task that does not create a declared output stores nothing. The cache assumes declared outputs capture everything a task produces. `--no-cache` turns both reading and writing off for one build. `forge cache` reports the entry count and size, and `forge cache clear` removes every entry.
## Build report

Every build records a report of the tasks it needed, in dependency order. The runner exposes it as `LastReport` after `Build` returns, on success and on failure alike, and the CLI prints it after the build. Each entry has a status and a reason:

- `ran`: the task ran. The reason is the rebuild reason from the skip and rebuild rules above, such as `input changed: src/main.go` or `dependency rebuilt: generate`. The entry carries how long the task ran, in milliseconds.
- `restored`: the task was out of date but its outputs came from the cache. The reason is the rebuild reason, such as `output missing: bin/app`.
- `skipped`: the task was up to date. The reason is `up to date`.
- `failed`: the task failed. The entry names the failing command, its exit status when the command started and exited nonzero, and the error message. A failure before any command runs, such as an unreadable input, carries the error and no command.
- `not-run`: the task never started because the build stopped after a failure. The reason names the dependency that failed or did not run, or says the build stopped after a failure elsewhere.

A summary counts each outcome. When the needed tasks contain a cycle, nothing runs and the report has no task entries.

`forge build --report` chooses the printed form. The default, `text`, prints one line per task plus the summary to standard error, after the progress lines and before the `done` or error line:

```
build report for app:
  gen: ran (input changed: version.txt)
  app: skipped (up to date)
summary: 1 ran, 0 restored, 1 skipped, 0 failed, 0 not-run
```

`--report=json` prints the report as indented JSON to standard output instead: `target`, `tasks` (each with `task`, `status`, `reason`, and `durationMs`, plus `command`, `exitStatus`, and `error` when a task failed), and `summary`. Command output still goes to standard output, so clean JSON needs quiet task commands. `--report=none` prints no report. Any other value is a usage error. Watch mode builds do not print a report; their progress lines are unchanged.

## Watch mode

Watch is a serial polling coordinator around the regular incremental
runner. Each observation parses the exact bytes used as the build-file
fingerprint and expands the selected dependency closure's source inputs.
It uses the existing portable wildcard expansion and file content hashes,
so an added wildcard match or a same-size edit changes the snapshot.
Declared outputs of reachable tasks are excluded from the watch source
set. The runner handles their ordering and rebuild decisions.

The first valid observation runs a build. Subsequent snapshots must stay
unchanged for the configured quiet period before another build attempt.
Returning to the last attempted snapshot drops a pending change. An
unreadable or invalid observation breaks the quiet period and its
diagnostic is printed only once until the observation changes or recovers.
Build errors do not exit the watch or repeat on an unchanged snapshot.
The baseline is the attempted pre-build snapshot, so source edits during
a build are visible on the next scan. Polls and builds never overlap,
and Ctrl+C stops after any active build returns. Tests advance logical
observation times explicitly instead of depending on wall-clock delays.
