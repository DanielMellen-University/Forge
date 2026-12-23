# Forge backlog

Forge is a build system written in Go. Each item is one PR with at least 20 small commits that each build and pass tests, merged with a normal merge after review and green CI on Linux and Windows.

1. **Repository setup, CI, and build file format (done).** Go module, command line skeleton, CI on Linux and Windows, and a build file format listing tasks, inputs, outputs, and commands. Done when `forge check` and `forge list` load a `forge.build` file, report errors with file, line, and column, and CI passes on ubuntu and windows.
2. **Dependency graph (done).** Build the graph from `deps` and from inputs that match another task's outputs, find a correct run order, and report cycles with the tasks involved.
3. **Rebuild on changed inputs (done).** Record input state after each run and skip tasks whose inputs and outputs are unchanged.
4. **Parallel runs (done).** Run independent tasks at the same time, with a concurrency setting.
5. **Output cache (done).** Store task outputs by a content key of inputs and commands, and restore them even after the outputs are deleted.
6. **Input file patterns (done, #6).** Allow patterns such as `src/*.go` and `src/**/*.go` in inputs.
7. **Environment and settings (done, #9).** Pass environment variables and settings from the build file and the command line into tasks.
8. **Watch mode (done, #7).** Watch inputs and rebuild when they change.
9. **Build report (done).** Report which tasks ran, which were skipped and why, and why a task failed.
10. **Graph drawing (done, #10).** Add a command that prints the dependency graph.
11. **Build profiles (done, #11).** Support profiles such as debug and release.
12. **Release v1.0.0 (candidate prep in #12; publication pending).** Build the documented Linux and Windows candidates, then tag and publish them only after reviewing the exact CI-green release commit and obtaining separate approval. This item is not complete until the release is verified.
