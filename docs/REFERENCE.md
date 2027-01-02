# Forge reference

## Build-file format

Forge reads UTF-8 text, with optional BOM and either LF or CRLF. An unquoted `#` starts a comment. Newlines separate statements. Identifiers start with a Unicode letter or underscore and may then also use digits, hyphens, and periods. Use double quotes for strings containing spaces, paths, or argument punctuation. Strings support backslash, quote, newline, and tab escapes. Newline-separated or comma-separated list entries, including a trailing comma, are accepted.

| Declaration | Meaning |
| --- | --- |
| `default TASK` | Default build target, used when no task is named. |
| `setting NAME = VALUE` | Project setting. Values may be empty but not contain NUL. |
| `task NAME { … }` | Named task, optionally with commands. A commandless task can group dependencies. |
| `profile NAME { … }` | Named configuration with optional `default`, `setting`, and `env` statements. |

Inside a task:

| Field | Meaning |
| --- | --- |
| `deps = [TASK, …]` | Explicit prerequisites. Every named task must exist. |
| `inputs = ["path", …]` | Literal inputs and wildcard patterns. |
| `outputs = ["path", …]` | Literal files owned by this task. Outputs must have unique producers. |
| `command = ["program", "arg", …]` | Run that program directly, with the given arguments, from the build-file directory. Repeat to run several commands in order. There is no implicit shell. |
| `env KEY = VALUE` | Set a literal value in this task's child environment. |
| `env KEY = setting NAME default VALUE` | Resolve a setting, optionally falling back to the binding's default. |

A matching declared output makes its producer an inferred prerequisite. Explicit dependencies take precedence over inferred duplicates. Tasks run only after their prerequisites, and a cycle is an error before execution.

Use build-file-relative paths and forward slashes on every platform. Absolute paths, drive-prefixed paths, backslashes and parent traversal are rejected. In an input, `*` matches within a segment and an entire `**` segment matches recursive paths. Patterns match case-sensitively, skip the root `.forge` state directory, and only expand to regular files. No match contributes no inputs. In profile-aware files, broad patterns also skip the reserved profile output tree unless they explicitly enter the selected artifact root.

Settings use portable ASCII names. The effective precedence is `--set` > profile setting > top-level setting > binding fallback. The last CLI override for a name wins, and `--set key=` sets an empty value. Profile environment bindings override matching task bindings. Forge inherits the parent environment, overlays explicit bindings for each child, and does not resolve settings from arbitrary inherited environment variables. Explicit effective environment values affect rebuild/cache keys, but are not stored as raw assignments in Forge's state or cache metadata. Do not put secrets in build files, arguments, or cacheable outputs.

Choose a profile with `--profile NAME`. Names are portable lowercase ASCII identifiers starting with a letter; the unselected configuration owns `default`. A named profile may change its default task, but an explicit task argument always wins. In a profile-aware file, literal `{{out}}` expands in declared paths and command arguments to `forge-out/NAME`, or `forge-out/default` for an unselected build. A named build's reachable tasks must declare their outputs under that scope. Profiles have separate incremental state and cache keys. Forge cannot sandbox commands; trusted task programs must honor the declared output paths.

## Commands

The default file is `forge.build` in the working directory. `-f FILE` selects a different file where supported. Exit codes are 0 for success or help, 1 for operational/build-file/task failures, and 2 for usage errors.

| Command | Options and behavior |
| --- | --- |
| `forge help` | Show global help. `forge -h` and `forge --help` also work. |
| `forge version` | Show the embedded source version. Alias: `forge --version`. |
| `forge check` | Validate declarations without running tasks. Options: `-f FILE`, `-h`. |
| `forge list` | Print task declarations, including their written commands, without running them. Options: `-f FILE`, `-h`. For a dependency-only view use `graph`. |
| `forge order [TASK]` | Print the order for the explicit or default target, or the whole graph if neither exists. Options: `-f FILE`, `--profile NAME`, `-h`. No execution. |
| `forge graph [TASK]` | Draw all tasks by default, or a target's prerequisite closure. Options: `-f FILE`, `--profile NAME`, `--format text\|dot\|mermaid`, `-h`. No execution. |
| `forge build [TASK]` | Run the target's required tasks, honoring incremental state and cached outputs. Options: `-f FILE`, `-j N` or `--jobs N`, `--profile NAME`, repeatable `--set NAME=VALUE`, `--no-cache`, `--report text\|json\|none`, `-h`. |
| `forge watch [TASK]` | Run the selected build and observe sources and configuration. Options: `-f FILE`, `-j N` or `--jobs N`, `--profile NAME`, repeatable `--set NAME=VALUE`, `--poll DURATION`, `--debounce DURATION`, `-h`. Press Ctrl+C to stop. |
| `forge cache` | Report entry count and size. Options: `-f FILE`, `-h`. |
| `forge cache clear` | Remove the selected project's cached entries across all profiles. It does not remove built outputs or incremental state. Options: `-f FILE`, `-h`. |

Damaged cache entries are misses. A successful rebuild replaces damaged cached contents on Linux, Windows and other platforms with cache locking. A failed cache save is reported separately from the task result; it does not publish partially written output blobs. Healthy entries and existing version 1 entries remain usable.

For build and watch, a jobs value of zero is automatic (one per CPU, up to eight). Watch defaults to polling every 250 ms and a 200 ms quiet period. For build, text reports go to standard error; JSON reports go to standard output, where task output can also appear. Use quiet task programs if the JSON is consumed by another tool.
