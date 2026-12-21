# NightGate Stream

**A self-hosted media-library backend written in Go.**

[![Go](https://img.shields.io/badge/Go-1.27.4-00ADD8?logo=go&logoColor=white)](go.mod)
[![Go CI](https://github.com/frankierosa/nightgate/actions/workflows/ci.yml/badge.svg)](https://github.com/frankierosa/nightgate/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
![Status: early prototype](https://img.shields.io/badge/Status-Early%20prototype-7C3AED)

> **Current status:** Working MKV scanner and in-memory catalog builder. This project is an early-stage Go backend portfolio project, **not yet a playable streaming server**. PostgreSQL, HTTP playback, Docker, gRPC, and Google TV support are planned.

NightGate Stream explores Go backend engineering through recursive filesystem scanning, subprocess integration, error handling, testable package boundaries, and CI. Its longer-term purpose is to organize locally stored media and make it available to a TV client over a home network.

## Implemented features

- Recursively discovers MKV files under a configurable library root, with case-insensitive extension matching.
- Ignores macOS AppleDouble sidecar files (names beginning with ._) and unrelated extensions.
- Accepts a -dir CLI flag; defaults to the current directory.
- Uses FFmpeg's ffprobe to read media durations.
- Records per-file probe failures and continues processing other files.
- Builds an **in-memory catalog** with filename-derived titles, paths relative to the library root, and duration in seconds.
- Merges scanned entries by relative path, so a newly scanned record replaces the existing record for that file.
- Loads catalog entries from JSON; a missing file starts as an empty catalog, while malformed JSON and other read errors are returned.
- Tests recursive discovery, missing directories, ffprobe results for a small MKV fixture and invalid files, and catalog failure handling.
- Runs Go tests and vet in GitHub Actions for pull requests targeting main.

### Not implemented yet

- Catalog JSON loading and merging are implemented as package functions but are not wired into the CLI; the app does not save or reload entries between runs.
- Persistent PostgreSQL storage or scheduled rescan reconciliation.
- HTTP APIs, movie playback, transcoding, user accounts, or a TV application.
- gRPC / Protocol Buffers or distributed services.
- Docker Compose, container builds, or GHCR releases.
- MP4 scanning, ISO processing, or additional media formats.

The current scanner supports MKV discovery only. Future support for unprotected disc image workflows does not imply copy-protection bypass.

## Current architecture

~~~mermaid
flowchart TD
    Drive["Local MKV directory"] --> Reader["mkvreader.ReadPath"]
    Reader --> Paths["Discovered file paths"]
    Paths --> Builder["catalog.Build"]
    Builder --> Probe["mkvreader.ReadDuration / ffprobe"]
    Probe --> Entries["In-memory catalog entries"]
    Probe --> Errors["Per-file failures"]
    Entries --> CLI["CLI: titles and durations"]
    Errors --> Stderr["stderr diagnostics"]
~~~

The catalog builder accepts a duration-reader function, making it possible to test processing behavior with a fake rather than spawning ffprobe for every case. Catalog paths are stored relative to the chosen library root.

## Requirements and local setup

- Go version declared in [go.mod](go.mod) (currently Go 1.27.4).
- FFmpeg, with the **ffprobe** executable available on PATH.
- An existing directory containing MKV files or a small test directory.

Clone the repository, install the prerequisites, and run:

~~~sh
ffprobe -version
go run . -help
go run . -dir "/path/to/media/library"
~~~

A macOS external-drive location might look like /Volumes/YourDrive/Movies; that is an **example**, not a configured personal path. Quote directory paths containing spaces. Running without -dir scans the current directory. If the root cannot be read, the CLI reports an error and exits nonzero; individual probe failures are reported while other files can still be cataloged in memory.

The CLI currently prints discovered file paths. Avoid posting logs that could reveal personal media names or drive locations.

## Testing and CI

~~~sh
go test ./... -count=1
go vet ./...
go test -race ./...
~~~

[Go CI](.github/workflows/ci.yml) runs tests and vet on pull requests to main and installs FFmpeg in the Actions environment. Docker build validation is not yet configured.

The small [two-seconds.mkv test fixture](internal/mkvreader/testdata/two-seconds.mkv) was created using FFmpeg specifically for testing, rather than extracted from a commercial movie. The test checks for roughly two seconds of duration. The original generation command has not yet been documented.

## Repository structure

~~~text
nightgate/
├── .github/
│   └── workflows/
│       └── ci.yml
├── .gitignore
├── LICENSE
├── README.md
├── go.mod
├── main.go                         # CLI entry point
└── internal/
    ├── catalog/
    │   ├── builder.go              # In-memory entries and probe failures
    │   ├── builder_test.go
    │   ├── data.go                 # Entry merge and JSON loading
    │   └── data_test.go
    └── mkvreader/
        ├── reader.go               # Recursive MKV discovery
        ├── reader_test.go
        ├── duration.go             # ffprobe integration
        ├── duration_test.go
        └── testdata/
            └── two-seconds.mkv     # FFmpeg-generated fixture
~~~

Tests are placed beside the Go packages they exercise. The testdata directory holds fixture files rather than Go packages.

## Planned architecture (future work)

~~~mermaid
flowchart TD
    Drive["Read-only external media library"] --> Scanner["Go scanner / ffprobe"]
    Schedule["Automatic rescan"] --> Scanner
    Scanner --> DB[("PostgreSQL")]
    DB --> API["Go catalog HTTP API"]
    Drive --> Playback["Go HTTP playback / seeking"]
    API --> TV["Google TV client"]
    Playback --> TV
    Worker["Optional gRPC media worker"] -.-> Scanner
~~~

A future database will distinguish movie records from physical playable files, allowing multiple copies of one title. A disconnected drive or incomplete scan **must not cause catalog entries to be deleted**. HTTP will serve video directly; gRPC and Protocol Buffers are intended for a separate service only if that boundary adds value.

## Roadmap

### Phase 1 — Scanner foundation
- [x] Recursive MKV discovery and macOS sidecar filtering.
- [x] Configurable library directory (-dir).
- [x] ffprobe duration extraction and per-file error reporting.
- [x] Two-second test fixture and duration tests.
- [x] In-memory catalog builder with relative paths.
- [x] GitHub Actions for unit tests and vet.
- [ ] Improve subprocess timeouts/cancellation and diagnostic privacy.
- [ ] Expand edge-case tests.

### Phase 2 — Persistent catalog
- [x] In-memory catalog entries, relative-path merge behavior, and JSON loading tests.
- [ ] Wire catalog loading into the CLI and implement saving after successful scans.
- [ ] Movie and playable-file domain models.
- [ ] PostgreSQL schema, migrations, and integration tests.
- [ ] Automatic rescans with safe disconnected-drive behavior.
- [ ] Optional metadata matching with manual corrections.

### Phase 3 — Local streaming
- [ ] Go HTTP catalog API and media byte-range streaming.
- [ ] Playback testing with one Google TV / Android TV client.
- [ ] Validate supported codecs, seeking, audio, and subtitles.
- [ ] Docker Compose and CI Docker build validation.

### Phase 4 — Release and research
- [ ] Semantic versioning and approved, version-tagged GHCR images.
- [ ] Optional gRPC / Protocol Buffers worker for independently deployed processing.
- [ ] Additional TV clients and supported formats.
- [ ] Investigate offline upscaling and similarity recommendations.

This roadmap describes future goals, not presently available features.

## Development practices and portfolio value

NightGate uses focused engineering tasks, feature branches, pull requests, and tests. The current code illustrates Go packages, filesystem APIs, subprocess error handling, dependency injection through function parameters, failure isolation, and automated CI. Future milestones will extend that experience into databases, service APIs, delivery, and operations.

The current Go module has no third-party Go dependencies.

## Media and security

This project is designed for media that you own or have permission to use. Do not commit personal movie backups, proprietary artwork, credentials, local configuration, or real movie-library logs. The test fixture is synthetic. When network-facing endpoints are added, they will need review for path traversal, access controls, and unintended exposure; running on a home network does not automatically make a service secure.

## License

NightGate Stream is provided under the [MIT License](LICENSE). This does not license third-party movie content or metadata.
