# Changelog

## 1.0.0

This section describes the version prepared in source. A source version does not itself establish a published release or tag.

- Build files define default tasks, dependencies, inputs, outputs, and ordered command arguments. Forge infers dependencies from declared output/input matches and diagnoses cycles before running tasks.
- Independent tasks can run in parallel. Content-based incremental checks skip up-to-date work, and the output cache can restore previously produced files.
- Input patterns support `*` within a path component and recursive `**`. Watch mode rebuilds after changes to sources, matches, or the build file.
- Build settings, child environments, and named profiles support different configurations. Named profiles use separate output trees, state, and cache-key scopes for declared artifacts.
- Build reports give task outcomes in text or JSON. Read-only graphs show task relationships in text, DOT, or Mermaid.
- Local release preparation supports checked Linux and Windows amd64 ZIP candidates and SHA-256 checksum sidecars.
