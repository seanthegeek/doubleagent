// Package textset finds a fixed list of texts in other texts in one pass
// over each, whatever the number of listed texts. A loop of strings.Index
// costs the length of the searched text once per listed text, which whoever
// controls the evidence decides. strings.Replacer takes the first listed
// text that matches, not the longest, so part of an overlapping secret would
// stay in the output, and it cannot say which texts occur; a caller needs
// the longest text that starts at each position to choose among overlaps.
//
// A Set is an Aho-Corasick automaton: a tree of the texts' prefixes where
// each node also links to the longest proper suffix of its prefix that is a
// node too, so a byte that leaves the tree falls back along those links
// instead of starting over. A Set built backward holds each text reversed
// and reads a searched text from its end, so the texts it reports at a
// position are those that start there.
package textset
