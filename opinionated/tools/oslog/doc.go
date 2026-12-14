//go:build darwin

// Package oslog provides helpers for emitting messages to the
// macOS unified logging system, mirroring Swift's os.Logger(subsystem:category:).
//
// Emission requires cgo. The C compiler expands the os_log macros and
// packs the arguments for the fixed "%{public}s" format. The generated
// bindings/frameworks/oslog package provides the read-side OSLogStore and
// OSLogEntry APIs.
package oslog
