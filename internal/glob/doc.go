// Package glob matches and expands the wildcard patterns ("globs") of the
// catalog tables: `*`, `?`, and bracket lists `[...]` and `[!...]` of bytes
// and ranges, matched byte by byte with ASCII case ignored on every
// platform; any other form matches nothing, and the catalog rules test
// refuses it. MatchPath tests a whole path (its `*` crosses `/`),
// MatchSegment one directory entry name, and Expand finds a pattern's
// matches inside a base; "Glob matching" in docs/internals.md says which
// table each serves.
//
// The language is the sh glob language the catalog is written in, which
// "make test-dash" compares with dash: a name starting with a dot is matched
// only by a segment starting with one, and negation is `[!...]`. Matching is
// by byte, so a name that is not valid UTF-8 matches predictably.
//
// Two needs the standard library does not meet. In path.Match `*` stops at
// `/`, where the EXCLUDES and SECRET_GLOBS tables need it to cross. And
// filepath.Glob compares each segment from the first wildcard on with the
// names its directory lists, case counting, and returns the literal
// segments before it as the pattern spells them, where one catalog line
// must reach a directory however an install or a mount spells it, and a
// match is spelled as the disk holds it. Expand also asks the image root's
// check before it lists a directory, reports each link it refused, and
// reads the disk only through osfile and fsmeta.
package glob
