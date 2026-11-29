// Package walk is the catalog walk: it expands the catalog tables under a
// base (a home, a project or a volume), gives a path several lines reach
// once, spelled as the disk lists it, claims nested matches, walks each
// match depth first and stages every file with its manifest row. docs/internals.md, "Glob matching" and
// "Claimed paths and case variants", has the rules.
//
// filepath.WalkDir lists each directory in name order and opens it itself;
// this walk opens each listing through fsmeta.OpenDir (on Windows, the
// opener that admits the directory first) and keeps the order the system
// gives. That order is the project's choice, which the manifest documents.
package walk
