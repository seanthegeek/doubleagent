// Package textlines splits text into lines, reads a file a line at a time,
// and names the character sets the analysis commands trim, as the formats
// they read specify them.
//
// A reader of a configuration or log format ends a line at LF or CRLF
// only and trims only ASCII whitespace, as the formats specify. A lone CR
// stays inside its line; Split also takes one CR that ends the text, as a
// line end whose LF is missing. The sets are meant for strings.Trim,
// strings.TrimLeft and strings.TrimRight, which read them as single bytes
// here since every character is ASCII.
//
// Where Go differs: strings.TrimSpace, strings.Fields and strings.EqualFold
// are Unicode-aware (EqualFold matches the Kelvin sign U+212A with k), so
// the ASCII forms here keep U+00A0 and other Unicode spaces inside a value.
// Invalid UTF-8 becomes one U+FFFD per bad byte, where strings.ToValidUTF8
// gives one per run of bad bytes. A bufio.Scanner stops at a line longer
// than its buffer (64 KiB unless told otherwise) with "token too long";
// Split takes text already in memory and has no such limit, and ReadLines
// flags a line longer than its caller's bound without keeping it and reads
// on, so a file of any size is read in memory bounded by one line.
package textlines
