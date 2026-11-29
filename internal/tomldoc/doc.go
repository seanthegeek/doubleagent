// Package tomldoc reads a TOML 1.1 document into typed values: tables with
// their keys in byte order, arrays (arrays of tables included) in the
// document's order.
//
// The reading itself is done by github.com/BurntSushi/toml, whose Decode
// into a map gives the values but keeps no key order. This package turns
// that map into a Table whose keys are in byte order, so the same document
// gives the same rows on every run.
//
// Parse refuses a document over a size limit, or whose keys and arrays nest
// deeper than a depth limit (maxDocumentBytes and maxDepth), before reading
// it, with an *Error that says which; the reader has no bound of its own
// (docs/internals.md gives the measured cost).
package tomldoc
