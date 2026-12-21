# NightGate Stream

<p align="center">
  <strong>A Go backend project for cataloging and streaming a personal movie library.</strong>
</p>

<p align="center">
  <img alt="Go 1.27.4" src="https://img.shields.io/badge/Go-1.27.4-00ADD8?logo=go&amp;logoColor=white">
  <img alt="FFmpeg ffprobe" src="https://img.shields.io/badge/FFmpeg-ffprobe-007808?logo=ffmpeg&amp;logoColor=white">
  <img alt="MIT license" src="https://img.shields.io/badge/license-MIT-blue">
  <img alt="Project status - scanner prototype" src="https://img.shields.io/badge/status-scanner%20prototype-orange">
</p>

> **Portfolio project.** NightGate Stream applies Go filesystem APIs, subprocess integration, automated testing, and incremental backend design to a self-hosted movie library.

## Contents

- [Project overview](#project-overview)
- [Problem and objectives](#problem-and-objectives)
- [Current implementation](#current-implementation)
- [Proposed architecture](#proposed-architecture)
- [Technology stack](#technology-stack)
- [Data and persistence](#data-and-persistence)
- [Testing and continuous integration](#testing-and-continuous-integration)
- [Run locally](#run-locally)
- [Project structure](#project-structure)
- [Development workflow](#development-workflow)
- [Roadmap](#roadmap)
- [Versioning and container publishing](#versioning-and-container-publishing)
- [Portfolio value](#portfolio-value)
- [License](#license)

## Project overview

NightGate Stream is designed to turn personal DVD, Blu-ray, and HD DVD movie backups stored on an external drive into a browsable, self-hosted library. The goal is to show useful movie details and stream a selected title to a TV or mobile device.

The current prototype scans an existing MKV library, reads each file's runtime, and builds in-memory catalog entries. Catalog JSON loading and merge logic are implemented and tested, but the CLI does not yet load or save catalog data between runs. PostgreSQL persistence, a playback API, and client apps are planned.

## Problem and objectives

| Library challenge | Project approach |
|---|---|
| Backups are spread across folders | Recursively discover MKV files under one library root. |
| Filenames contain limited movie information | Probe technical metadata and use title and release-year hints to match catalog details. |
| Libraries change as backups are added or removed | Reconcile changes through scheduled scans. Preserve the catalog when the drive is unavailable or the scan is incomplete. |
| The same movie can have several playable copies | Associate multiple files with one movie, including an original backup and an optional upscale. |
| Playback differs by device | Verify seeking, subtitles, and alternate audio on one client before expanding platform coverage. |

## Current implementation

- Recursively discovers `.mkv` files, including uppercase and mixed-case extensions.
- Skips macOS `._` metadata sidecars and files with other extensions.
- Runs `ffprobe` for each discovered movie and collects its runtime in seconds.
- Displays the path and runtime in minutes from the CLI.
- Reports per-file `ffprobe` errors and continues processing other movies.
- Tests discovery across subdirectories, sidecar exclusion, and missing library directories.
- Builds in-memory catalog entries from scanned paths, with a filename-derived title, relative path, and probed duration.
- Merges rescanned entries by relative path, allowing the newest scan to replace an existing record.
- Loads catalog entries from JSON. A missing file is treated as an empty catalog; malformed JSON and other read errors are returned to the caller.

The CLI accepts a `-dir` flag for selecting the library directory. Catalog entries currently exist only in memory during a run; JSON loading and merging are package functions and are not yet wired into the CLI.

## Proposed architecture

```mermaid
flowchart TD
    Drive["External media drive"] --> Scanner["Go scanner and ffprobe"]
    Schedule["Scheduled rescans"] --> Scanner
    Scanner --> Catalog[("PostgreSQL catalog")]
    Catalog --> API["Go catalog API"]
    Drive --> Playback["HTTP playback endpoint"]
    API --> Client["TV or mobile client"]
    Playback --> Client
```

The scanner reads media from a read-only volume mount and records technical details in the catalog. The playback endpoint reads the selected file from the same volume. Docker Compose will run the Go server and PostgreSQL. A separate worker or gRPC boundary can be evaluated when media processing has independent deployment needs.

## Technology stack

| Area | Technology | Status |
|---|---|---|
| Backend | Go 1.27.4 and the standard library | Scanner implemented |
| Media inspection | FFmpeg's `ffprobe` | Runtime extraction implemented |
| Automated tests | Go `testing` | Scanner, duration, and catalog coverage implemented |
| Catalog | PostgreSQL with Go database access and migrations | Planned |
| Playback | HTTP | Planned |
| Local deployment | Docker and Docker Compose | Planned |
| CI and releases | GitHub Actions and GitHub Container Registry | PR test and vet workflow implemented; image publishing planned |

## Data and persistence

The proposed catalog stores display title, release year, genres, and summary on a movie record. Each playable file has its own relative path, measured runtime, format, and track metadata. Relative paths allow macOS and Docker to mount the same library at different locations.

Start with a filename-derived title. Add metadata enrichment later and allow confirmation when more than one title matches. Apply additions, updates, and removals after a successful scan. Preserve the catalog and mark the library unavailable if the drive disconnects or the scan fails.

## Testing and continuous integration

```sh
go test -v ./...
go vet ./...
```

Tests cover nested MKVs, case-insensitive extensions, macOS sidecar exclusion, missing paths, duration extraction, catalog merging, and JSON loading with valid, missing, and malformed files. The GitHub Actions workflow runs `go test ./...` and `go vet ./...` on pull requests targeting `main`. Docker image build validation is not configured yet.

## Run locally

Install the Go version declared in [go.mod](go.mod) and make sure `ffprobe` is on your PATH. Mount a drive containing MKV backups. From the project root, pass the library path with `-dir`. Quote paths that contain spaces.

```sh
ffprobe -version
go run . -dir "/Volumes/MOVIES"
```

Run `go run . -help` to see the available options. If you omit `-dir`, the scanner starts in the current directory. If the directory does not exist, NightGate writes one error to stderr and exits with status `1`.

The scanner consumes existing MKV files. Keep personal backups outside the source tree. Whole-disc ISO support and an HD DVD import workflow can be evaluated separately.

## Project structure

```text
nightgate/
├── LICENSE
├── go.mod
├── main.go
└── internal/
    ├── catalog/
    │   ├── builder.go
    │   ├── builder_test.go
    │   ├── data.go
    │   └── data_test.go
    └── mkvreader/
        ├── reader.go
        ├── reader_test.go
        ├── duration.go
        ├── duration_test.go
        └── testdata/
            └── two-seconds.mkv
```

## Development workflow

1. Open an issue with the expected behavior and a way to verify it.
2. Create a focused branch, such as `feat/library-path`.
3. Implement the change and run the relevant checks.
4. Open a pull request with the reason for the change, test results, and any remaining limitations.
5. Merge after review and validation.

## Roadmap

### Phase 1 — Scanner preview

- [x] Discover MKV files and read runtimes.
- [x] Test file filtering and missing-directory handling.
- [x] Add the `-dir` flag and report a missing directory on stderr with exit status `1`.
- [x] Report per-file probe diagnostics and continue scanning after a bad MKV.
- [x] Add a duration test with a small fixture.
- [x] Run Go tests and vet in GitHub Actions on pull requests.

### Phase 2 — Persistent catalog

- [x] Define in-memory catalog entries and merge rescanned files by relative path.
- [x] Load existing catalog entries from JSON and test valid, missing, and malformed files.
- [ ] Wire catalog loading and saving into the CLI; choose and document the catalog file location.
- [ ] Add PostgreSQL migrations and separate movie and playable-file records.
- [ ] Add metadata matching and scheduled rescans.
- [ ] Verify that an unplugged drive preserves the catalog and reconnecting restores availability.

### Phase 3 — Streaming preview and release

- [ ] Browse the catalog and play a movie on one target device.
- [ ] Verify seeking, subtitles, and alternate audio.
- [ ] Add Docker Compose and CI image validation.
- [ ] Publish a tagged preview once a clean checkout can reproduce the setup.

### Phase 4 — Clients and media enhancements

- [ ] Evaluate Google TV and Android TV, Fire TV, Apple TV, Android mobile, and iPhone and iPad clients.
- [ ] Compare offline 4K upscaling with original playback using short sample clips.
- [ ] Establish a metadata-based recommendation baseline and measure AI-assisted similarity against it.

## Versioning and container publishing

**Proposed first release:** `v0.1.0` as a scanner preview. Document the required tools, supported media, and verified platforms. After the streaming container is reproducible, configure GitHub Actions to publish version-tagged images to GHCR. The repository stays private until the owner decides to release it publicly.

## Portfolio value

The prototype demonstrates Go package design, filesystem traversal, subprocess error handling, and tests that run without a personal media drive. The roadmap extends that work into catalog modeling, PostgreSQL integration, HTTP playback, and reproducible delivery.

## License

NightGate Stream is licensed under the MIT License. See [LICENSE](LICENSE).
