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
- Reads and validates the library ID from a `.nightgate-library` JSON marker.
- Provides `ValidateIdentity` to compare a marker ID with an expected catalog ID. The CLI does not yet call it.
- Runs Go tests and vet in GitHub Actions for pull requests targeting main.

### Not implemented yet

- Persisting the library ID in the catalog and enforcing identity validation during CLI scans.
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
    CLI["CLI"] --> Load["catalog.LoadEntries"]
    CLI --> Reader["mkvreader.ReadPath"]
    Reader --> Paths["Discovered file paths"]
    Paths --> Builder["catalog.Build"]
    Builder --> Probe["mkvreader.ReadDuration / ffprobe"]
    Probe --> Entries["In-memory catalog entries"]
    Probe --> Errors["Per-file failures"]
    JSON["Catalog JSON file"] --> Load
    Load --> Merge["catalog.MergeEntries"]
    Entries --> Merge
    Merge --> Save["catalog.SaveEntries"]
    Save --> JSON
    Entries --> Print["CLI: titles and durations"]
    Errors --> Stderr["stderr diagnostics"]
~~~

The catalog builder accepts a duration-reader function, making it possible to test processing behavior with a fake rather than spawning ffprobe for every case. Catalog paths are stored relative to the chosen library root.

## Development tracker

Return to this section to see the active task and the order of upcoming work. Update the checkboxes as each step is completed.

**Active task — Associate a catalog with a library ID**

- [x] Define `Identity` with a library ID and display name.
- [x] Implement `ReadIdentity` to read `.nightgate-library` and validate the ID.
- [x] Test valid, missing, malformed, empty, and whitespace IDs.
- [x] Implement and test `ValidateIdentity` for matching, different, empty, and whitespace IDs.
- [ ] Design how to persist the expected library ID alongside catalog entries and handle existing JSON catalogs.
- [ ] Connect identity validation to the CLI before scanning or saving.
- [ ] Test that missing or mismatched identities preserve the saved catalog.

The marker is a small JSON file stored on the media drive, for example `{"id":"home-movies-001","name":"Home Movie Library"}`. The ID identifies the library across mount paths. The expected ID must be stored independently of the marker. A missing or mismatched marker means the scan cannot be trusted.

**Upcoming tasks**

- [ ] Design safe handling of removed files after a complete scan of the correct library.
- [ ] Add TMDB search using title and release year when available.
- [ ] Review ambiguous matches and fetch details by confirmed TMDB movie ID.
- [ ] Store confirmed movie metadata and poster paths alongside file records, and reuse it on later scans.
- [ ] Expose metadata through the catalog API for the future TV interface.

### Proposed library and metadata flow

The following flow is planned. The identity functions exist, but CLI integration, catalog ID storage, and TMDB matching are still planned.

~~~mermaid
flowchart TD
    Drive["Library root"] --> Marker["Read .nightgate-library"]
    Marker --> Check{"Expected library ID?"}
    Check -->|No| Preserve["Preserve saved catalog"]
    Check -->|Yes| Scan["Scan MKV files"]
    Scan --> Probe["Read technical metadata with ffprobe"]
    Probe --> Match["Search TMDB or reuse confirmed ID"]
    Match --> Review["Confirm ambiguous matches"]
    Review --> Store["Save movie metadata and file paths"]
    Store --> API["Future catalog API"]
    API --> TV["Future TV app"]
~~~

An MKV may contain a title and technical metadata. TMDB movie IDs identify movies in TMDB and require a separate match. Keep the TMDB access token on the server and follow [TMDB attribution guidance](https://developer.themoviedb.org/docs/faq). Poster URLs can be built from the [image configuration and poster path](https://developer.themoviedb.org/docs/image-basics).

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
    ├── library/
    │   ├── library.go              # Read and validate library identity
    │   └── library_test.go         # Identity and ID validation tests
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

The current CLI does not yet read the library marker or enforce a catalog ID. A future database will distinguish movie records from physical playable files, allowing multiple copies of one title. A disconnected drive or incomplete scan **must not cause catalog entries to be deleted**. HTTP will serve video directly; gRPC and Protocol Buffers are intended for a separate service only if that boundary adds value.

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
- [x] Read and validate library marker IDs with unit tests.
- [ ] Store the catalog library ID and validate it before CLI scans.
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
