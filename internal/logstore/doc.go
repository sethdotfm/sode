// Package logstore holds Sode's four log stores and their records. They are History (Entry and the tie records), the
// Communication Log store (SentLog), the router link Uptime and the Settings saves log (SaveLog). Each store has its
// own lock and takes no lock of its caller.
//
// Lock rule: a method that writes a file is never called with App.mu held. Each store says on its type which of its
// methods write. Uptime's State, Note, Range, Record and Snapshot do not wait on disk, so they are safe under App.mu.
// One exception is known: Uptime.SetRouter, on the rare rename of the first router.
//
// The file formats, file names, caps and JSON names are stored and sent names: they do not change (bytes_test.go).
package logstore
