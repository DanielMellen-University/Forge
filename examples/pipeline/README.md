# Offline pipeline example

This synthetic project uses Go's standard library. Copy this folder to a scratch location before editing the sample files. Run Forge from the copy, or use `-f /path/to/copy/forge.build`.

1. Inspect the plan: `forge graph --profile debug`. The red and blue tasks are independent. The report has two inferred prerequisites because its inputs name their outputs.
2. Run `forge build --profile debug -j 2`, then `forge build --profile release -j 2`. The build reports are under `forge-out/debug/report.txt` and `forge-out/release/report.txt`, respectively. The recursive red pattern includes `data/red/nested/note.txt`.
3. Repeat the debug build and look for skipped tasks. In the scratch copy, delete only the generated `forge-out/debug/red.txt` (PowerShell: `Remove-Item forge-out/debug/red.txt`). Build debug again and look for `red restored from cache`. The release copy is unchanged.
4. Run `forge watch --profile debug -j 2`. Edit `data/red/nested/note.txt`, or add another `.txt` in that directory. The red task and report update; an unchanged blue task can be skipped. Press Ctrl+C to exit. Watch does not treat generated reports as source inputs.

Use `forge cache` in the scratch copy to inspect the output cache. Ignore `.forge/` and `forge-out/` if adapting the example for your own project.
