# Forge

Forge is a small build system written in Go. A project describes its build in a `forge.build` file as a list of tasks, each with inputs, outputs, and commands.

Forge is early in development. It can load, check, and list build files today. Running tasks comes in later releases.

## Install

Forge needs Go 1.24 or newer.

```sh
git clone https://github.com/DanielMellen-University/Forge.git
cd Forge
go build -o bin/forge ./cmd/forge
```

## Usage

```
forge <command> [options]

Commands:
  check      Check the build file for errors
  list       List the tasks in the build file
  help       Show this help
  version    Show the forge version
```

Both `check` and `list` read `forge.build` in the current folder. Use `-f` to read another file.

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

[DESIGN.md](DESIGN.md) describes the full format, and [examples/hello](examples/hello) has a complete example. [BACKLOG.md](BACKLOG.md) lists the planned work.

## Development

```sh
gofmt -l .
go vet ./...
go test ./...
```

## License

MIT. See [LICENSE](LICENSE).
