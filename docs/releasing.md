# Releasing TRACR

From a clean checkout, use GoReleaser v2.12.7 and the Go version in `go.mod`
to check the release locally without publishing anything:

```sh
go test ./...
goreleaser check
goreleaser release --snapshot --clean --release-notes CHANGELOG.md
(cd dist && sha256sum -c checksums.txt)
```

Check that `dist/` contains archives for Linux and macOS, on amd64 and arm64.
Extract the archive for your machine and run `./tracr --version` and
`./tracr doctor`. Snapshot version strings differ from tagged release versions.

After release approval, update `CHANGELOG.md` with the release notes and tag
the approved commit on `main` with the release version (for example, `v0.1.0`).
Push only that tag. The Release workflow runs tests first, then publishes the
archives and `checksums.txt` to GitHub Releases. Check the workflow run and
the release assets; do not upload them manually.

The Homebrew cask uses `skip_upload: true`. No tap credentials are configured;
do not create the tap or publish the cask as part of this workflow.
