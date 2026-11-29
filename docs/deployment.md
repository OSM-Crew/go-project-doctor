# Deployment

This repository publishes `go-project-doctor` when a semantic version tag is pushed to GitHub.

## Continuous integration

The workflow in `.github/workflows/ci.yml` runs on pull requests and pushes to `main`. It checks formatting, runs the test suite with the race detector, runs `go vet`, and builds every package.

## Create a release

Merge the release-ready changes to `main`, then create and push an annotated or lightweight version tag:

```powershell
git switch main
git pull --ff-only origin main
git tag v0.0.1
git push origin main
git push origin v0.0.1
```

Pushing the `v0.0.1` tag starts the release workflow. The workflow builds Linux, Windows, and macOS AMD64 binaries, uploads them as workflow artifacts, and creates a GitHub release whose assets are the generated binaries.

## Verify a release

1. Open the repository's **Actions** tab and confirm that the `CI and release` workflow passed.
2. Open **Releases** and verify that the tag, release notes, and binary assets exist.
3. Download the binary for the target platform and run:

```powershell
.\go-project-doctor-windows-amd64.exe .
```

For Linux or macOS, mark the downloaded binary executable where applicable:

```bash
chmod +x ./go-project-doctor-linux-amd64
./go-project-doctor-linux-amd64 .
```

## Rebuild or roll back

To rebuild a version from source:

```powershell
git checkout v0.0.1
go test -race ./...
go vet ./...
go build -trimpath -o dist/go-project-doctor ./cmd/go-project-doctor
```

To correct a bad tag, delete and recreate it only while coordinated with all consumers:

```powershell
git push origin :refs/tags/v0.0.1
git tag -d v0.0.1
git tag v0.0.1
git push origin v0.0.1
```
