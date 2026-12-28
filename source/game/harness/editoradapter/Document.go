// Package editoradapter exposes the world harness against an editor document.
// It uses the same operations, safety rules, queries, and planner as the live
// session adapter, but committed levels flow through the document's undo stack.
package editoradapter

import "gokeen/levels"

// Document is the small editor contract needed by the adapter. HarnessBase
// returns the current working copy. CommitHarness is called only after a fully
// validated transaction and must atomically record undo state and install next.
type Document interface {
	HarnessBase() *levels.Level
	CommitHarness(previous, next *levels.Level) error
}
