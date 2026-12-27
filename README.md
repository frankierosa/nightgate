# NightGate Stream

**A self-hosted media-library backend written in Go.**

[![Go](https://img.shields.io/badge/Go-1.27.4-00ADD8?logo=go&logoColor=white)](go.mod)
[![Go CI](https://github.com/frankierosa/nightgate/actions/workflows/ci.yml/badge.svg)](https://github.com/frankierosa/nightgate/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
![Status: early prototype](https://img.shields.io/badge/Status-Early%20prototype-7C3AED)

> **Current status:** Working MKV scanner with a JSON catalog stored between CLI runs. This project is an early-stage Go backend portfolio project, **not yet a playable streaming server**. PostgreSQL, HTTP playback, Docker, gRPC, and Google TV support are planned.

NightGate Stream explores Go backend engineering through recursive filesystem scanning, subprocess integration, error handling, testable package boundaries, and CI. Its longer-term purpose is to organize locally stored media and make it available to a TV client over a home network.

## Implemented features

- Recursively discovers MKV files under a configurable library root, with case-insensitive extension matching.
- Ignores macOS AppleDouble sidecar files (names beginning with ._) and unrelated extensions.
- Accepts `-dir` for the library directory and `-catalog` for the JSON file. Defaults are `.` and `catalog.json`.
- Uses FFmpeg's ffprobe to read media durations.
- Records per-file probe failures and continues processing other files.
- Builds an **in-memory catalog** with filename-derived titles, paths relative to the library root, and duration in seconds.
- Merges scanned entries by relative path, so a newly scanned record replaces the existing record for that file.
- Loads catalog entries from JSON, merges scanned entries by relative path, and saves the result to the selected file.
- A missing catalog starts empty. Malformed JSON or other read errors stop the CLI before saving.
- Tests recursive discovery, missing directories, ffprobe results for a small MKV fixture and invalid files, and catalog failure handling.
- Runs Go tests and vet in GitHub Actions for pull requests targeting main.

### Not implemented yet

- Removal of entries for files no longer present. Merging currently retains previously saved entries.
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
    JSON["Catalog JSON file"] --> Load["catalog.LoadEntries"]
    Load --> Merge["catalog.MergeEntries"]
    Entries --> Merge
    Merge --> Save["catalog.SaveEntries"]
    Save --> JSON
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
go run . -dir "/path/to/media/library" -catalog "/path/to/catalog.json"
~~~

A macOS external-drive location might look like /Volumes/YourDrive/Movies; that is an **example**, not a configured personal path. Quote directory paths containing spaces. Running without -dir scans the current directory. If the root cannot be read, the CLI reports an error and exits nonzero; individual probe failures are reported while other files can still be cataloged in memory.

The catalog path defaults to `catalog.json` in the working directory. Its parent directory must exist and be writable. Keep the catalog outside the media drive if you want it available when the drive is disconnected. A new scan replaces matching relative paths and retains entries for files no longer present. The CLI prints the titles and durations found in the current scan.

The CLI currently prints discovered file paths. Avoid posting logs that could reveal personal media names or drive locations.

## Testing and CI

~~~sh
go test ./... -count=1
go vet ./...
go test -race ./...
~~~

[Go CI](.github/workflows/ci.yml) runs tests and vet on pull requests to main and installs FFmpeg in the Actions environment. Docker build validation is not yet configured.

The CLI regression test builds the executable in a temporary directory, points it at a missing library, and checks that it exits with status 1 and preserves the saved catalog. This covers a missing directory; an empty mount point requires separate handling.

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
├── main_test.go                    # CLI regression test
└── internal/
    ├── catalog/
    │   ├── builder.go              # In-memory entries and probe failures
    │   ├── builder_test.go
    │   ├── data.go                 # Entry merge and JSON loading/saving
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

## Proposed architecture

The target design is a self-hosted Go service that indexes a read-only media library, stores its catalog in PostgreSQL, and serves a Google TV client over the home network. The design below is a proposal. The current implementation remains the CLI scanner and JSON catalog described above.

~~~mermaid
flowchart TD
    Library["Read-only media library"] --> Scanner["Scanner and ffprobe"]
    Scheduler["Rescan scheduler"] --> Scanner
    Scanner --> Catalog["Catalog service"]
    Catalog <--> DB[("PostgreSQL")]
    TV["Google TV / Android TV client"] --> API["Go HTTP API"]
    API --> Catalog
    API --> Playback["Playback handler"]
    Playback --> Library
    Playback --> TV
    Worker["Optional processing worker"] -. "Future gRPC boundary" .-> Catalog
~~~

### Components and responsibilities

| Component | Proposed responsibility |
| --- | --- |
| Library scanner | Discover MKV files, read technical metadata with ffprobe, and report individual failures while continuing the scan. Keep the media library read only. |
| Rescan scheduler | Run scans periodically and prevent overlapping scans of the same library. Record scan status and surface failures. |
| Catalog service | Reconcile scan results with stored records, manage movie metadata and associate movies with playable files. |
| PostgreSQL | Persist libraries, movies, playable files and scan status. Use versioned migrations for schema changes. |
| HTTP API | Return catalog lists and movie details to the TV client. Resolve playback requests through catalog identifiers. |
| Playback handler | Serve supported files using HTTP byte ranges so the client can seek. Return appropriate media headers and report unavailable files. |
| TV client | Browse the catalog, select a playable copy, and use the device player for playback and seeking. |

### Catalog and scan lifecycle

A movie represents the title and its metadata. A playable file represents one physical copy, with its library, relative path, duration and technical details. Multiple playable files can refer to the same movie. Store paths relative to the library root so a drive can be remounted without rewriting every record.

A scan should establish that the library is available, discover files, probe their metadata, and update matching records. Only reconcile missing files after a successful, complete scan of an available library. A disconnected drive, failed traversal or interrupted scan must preserve existing records. A single probe failure should be recorded without treating the file as removed. The exact policy for marking files unavailable or deleting records remains to be decided.

### Playback and client access

The client should request movie details from the HTTP API and pass a playable file identifier to the playback endpoint. The server resolves that identifier within the configured library. Playback should support byte-range requests and seeking for formats the device can decode. Codec, audio and subtitle compatibility must be validated on the target TV. Transcoding is outside the initial playback milestone and may be evaluated later.

### Deployment and future work

Start with one Go service and PostgreSQL. Docker Compose is planned for local deployment with a read-only media mount and persistent database storage. Configuration should cover the library root, database connection, listening address and scan interval. Network access and authentication requirements need to be decided before exposing the service beyond the intended home network.

A separate gRPC worker and Protocol Buffers are optional future choices for independently deployed processing. The initial HTTP playback path does not depend on that worker. API routes, schema details, scan scheduling defaults and deployment configuration remain open design decisions.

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
- [x] In-memory catalog entries, relative-path merge behavior, and JSON load/save tests.
- [x] Load, merge, and save the JSON catalog from the CLI.
- [x] Preserve the saved catalog when the library directory is missing.
- [ ] Handle removed files and disconnected libraries without losing saved entries.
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
