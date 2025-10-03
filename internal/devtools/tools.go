package devtools

// This package provides small developer helpers. It is not imported by runtime code.
// Intent is to document handy commands and helpers for contributors.

// Suggested commands (for reference):
// - go test ./... -coverprofile=coverage.out
// - go tool cover -func=coverage.out
// - go tool cover -html=coverage.out -o coverage.html
// - go test ./cmd/dotman -run E2E -v
// - go test ./cmd/dotman -run FuzzExtractTar -fuzz=Fuzz -fuzztime=10s

// Constants are here to avoid accidental typos if referenced in scripts.
const (
	CoverProfile = "coverage.out"
	CoverHTML    = "coverage.html"
)
