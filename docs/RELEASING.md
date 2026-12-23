# Prepare a Forge release

These steps produce **local candidate files only**. A source version, candidate ZIP, or merged prep PR is not a GitHub release. Nothing in the build or packaging commands creates a tag, uploads an asset, or triggers a publishing workflow.

## Verify the source

1. Use a clean checkout of the exact reviewed commit on `main`. Record its full SHA and confirm required Linux and Windows CI passed **on that commit**, not only on its PR head.
2. Match the embedded version and `CHANGELOG.md`. For this candidate the source version is `1.0.0`; the proposed Git tag is `v1.0.0`.
3. Use the same Go 1.24+ patch release for both builds. Run `gofmt -l .`, `go vet ./...`, and `go test ./...`. Native CI also builds a new binary, packages it, verifies its checksum, and runs the extracted binary on each platform. The pipeline test runs trusted local synthetic tasks only.

## Produce local candidates

From the checkout root, use a fresh output directory. Example for a POSIX shell (the Windows binary is cross-compiled here):

```sh
mkdir -p candidate/bin candidate/dist
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -buildvcs=false -o candidate/bin/forge-linux ./cmd/forge
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -buildvcs=false -o candidate/bin/forge-windows.exe ./cmd/forge
go run ./cmd/forgepack -binary candidate/bin/forge-linux -os linux -arch amd64 -out candidate/dist
go run ./cmd/forgepack -binary candidate/bin/forge-windows.exe -os windows -arch amd64 -out candidate/dist
```

The packager accepts amd64 ELF with a System V or Linux ABI and amd64 Windows-console PE. It rejects expressly foreign ELF ABIs and non-console PE variants without running the binary. It reads the fixed documents through the selected checkout, rejects symlinked document paths, and refuses to overwrite any candidate file. It does not authenticate a prebuilt binary or independently establish its version. Use binaries built from the verified checkout. Archives contain the executable, README, MIT license, changelog, and command/build-file reference. Fixed entry ordering and metadata make the archive repeatable for identical binary and document inputs with the same Go toolchain.

Verify the two ZIPs against the supplied `.sha256` sidecars (for example, `sha256sum -c *.sha256` in the candidate directory, or PowerShell `Get-FileHash -Algorithm SHA256` and compare to the sidecar). On each native platform unpack a candidate and confirm the extracted executable reports `forge 1.0.0`. The only proposed binary targets are Linux and Windows amd64; no ARM64 artifact is claimed.

## Separate publication gate

Do not create the tag or publish assets until the owner specifically approves publication. After approval, a maintainer verifies that `v1.0.0` is not already assigned to a different commit, creates the tag at the reviewed CI-green `main` SHA, and publishes a GitHub release with the two verified ZIPs and checksum sidecars. Confirm the remote tag SHA and the release asset list before closing FG-012.
