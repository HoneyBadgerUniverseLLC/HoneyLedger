# HB SunRise consolidation

SunRise is maintained in `apps/sunrise/` as an independent application. The original standalone repository and its published releases remain available while the release migration is qualified.

## Build and test

From `apps/sunrise/`, run `go test ./...`, `go vet ./...`, and `go build ./cmd/hb-sunrise`. The desktop uses its own module in `desktop/`; follow the application's build guide. The root SunRise CI workflow tests the CLI and desktop without mixing dependencies with the HoneyLedger Electron application.

## Shared engine roadmap

Both applications have `pkg/converters/msmoney` and `pkg/converters/export`. The MSISAM decoder directory currently compares byte-for-byte, but the readers, validation, extraction and export layers differ. HoneyLedger also has its own transaction importer and table adapter. Preserve these behavioral differences until cross-application synthetic fixture and regression tests establish parity. Extract a common Go module only after that verification; do not add network or telemetry requirements to SunRise.

## Release migration

The original SunRise version tags and binaries remain in its original repository. Do not use HoneyLedger's unprefixed version tags for SunRise builds. Future SunRise releases should use a distinct `sunrise/vX.Y.Z` tag namespace and explicitly scoped workflows. The imported historical release and Snap workflows are retained for reference, not activated at the root. Do not archive the original until independent publishing and distribution are qualified.
