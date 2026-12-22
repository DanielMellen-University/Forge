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
statement  = default | task ;
default    = "default" value newline ;
task       = "task" identifier "{" { newline | field } "}" newline ;
field      = key "=" list ( newline | before "}" ) ;
key        = "deps" | "inputs" | "outputs" | "command" ;
list       = "[" [ value { ( "," | newline ) value } [ "," ] ] "]" ;
```

Lists may span lines, items may be separated by commas or newlines, and a trailing comma is allowed.

### Meaning

| Item | Meaning |
| --- | --- |
| `default name` | The task built when no task is named. Optional, at most once. |
| `task name { ... }` | Declares a task. Names are unique within a file. |
| `deps = [...]` | Tasks that must finish before this one starts. |
| `inputs = [...]` | Files the task reads. |
| `outputs = [...]` | Files the task writes. Each output belongs to at most one task. |
| `command = [...]` | One command as an argument list. May be repeated; commands run in order. |

A task with no commands is allowed. It can group other tasks through `deps`.

Commands are argument lists, not shell lines. Forge will start the program directly, so a build file behaves the same on Linux and Windows and needs no quoting rules for a shell.

### Paths

Inputs and outputs are paths relative to the folder that holds the build file, and always use `/` as the separator. Absolute paths, drive letters, backslashes, and `..` elements are rejected. `.` elements, repeated slashes, and a trailing slash are ignored when paths are compared, so `./bin/app` and `bin/app` name the same file.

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

### Reserved for later items

These names are not accepted yet, and adding them later does not change existing files:

- Top level `profile` blocks for build profiles such as debug and release, and a `settings` block or top level keys for options such as the concurrency limit.
- An `env` key in a task, and file level environment settings.
- Glob patterns such as `src/*.go` in `inputs`. They are valid paths today and will gain pattern meaning.
- A task key naming the working folder for its commands, if needed.

Dependencies between tasks come from `deps` and from an input of one task matching an output of another. Both feed the dependency graph.

## Packages

- `cmd/forge`: program entry point.
- `internal/cli`: command line parsing, commands, and exit codes. Exit codes are 0 on success, 1 when a build file cannot be read or is invalid, and 2 for usage errors.
- `internal/buildfile`: lexer, parser, syntax tree, validation, and path rules. Later graph, cache, and runner packages build on the syntax tree.
