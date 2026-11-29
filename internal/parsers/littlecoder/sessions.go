package littlecoder

import (
	"os"

	"github.com/seanthegeek/doubleagent/internal/input"
	"github.com/seanthegeek/doubleagent/internal/jsonvalue"
	"github.com/seanthegeek/doubleagent/internal/parserkit"
	"github.com/seanthegeek/doubleagent/internal/reason"
	"github.com/seanthegeek/doubleagent/internal/textlines"
)

// sessionIndex is one home's .pi/agent/sessions and its project
// directories, each listed once. A lookup looks only in the directories
// whose listing holds the name in any ASCII case, since a file system that
// ignores case finds the file under either spelling.
type sessionIndex struct {
	// artifact is the one the index was made for, whose home keeps the
	// listings.
	artifact *input.Artifact
	sessions string
	// failure is the answer of every lookup when sessions could not be
	// listed.
	failure  parserkit.Problems
	projects *parserkit.ChildListings
}

// listSessions lists the sessions directory and each of its project
// directories once.
func (p *Parser) listSessions(artifact *input.Artifact, sessions string) *sessionIndex {
	index := &sessionIndex{artifact: artifact, sessions: sessions, projects: &parserkit.ChildListings{}}
	p.Work.Add("pi session directory listings", 1)
	var listed parserkit.Directory
	var names []string
	info, err := lstatPresent(sessions)
	if err == nil && isDirectory(info) {
		listed, _ = parserkit.DirectoryAt(artifact, sessions)
		var entries []os.DirEntry
		if entries, err = parserkit.ReadDir(sessions); err == nil {
			for _, entry := range entries {
				names = append(names, entry.Name())
			}
		}
	}
	if err != nil {
		index.failure = parserkit.Problems{{Message: reason.Unreadable(sessions, err)}}
		return index
	}
	index.projects = parserkit.ListChildren(listed, names, textlines.LowerASCII, p.Work, "pi project directory listings")
	return index
}

// header returns the header of the session file name in the first project
// directory, by name, that holds it, else the first problem met in that
// order.
func (x *sessionIndex) header(name string, work parserkit.Work) (jsonvalue.Value, parserkit.Problems) {
	if x.failure != nil {
		return jsonvalue.NewNull(), x.failure
	}
	var firstFailure parserkit.Problems
	failedAt := -1
	for _, place := range x.projects.Holders(name) {
		work.Add("pi session file candidates", 1)
		header, failure, found := projectSession(x.artifact, x.projects.Directory(place).Path(), x.sessions, name)
		if found {
			return header, failure
		}
		if firstFailure == nil && failure != nil {
			firstFailure, failedAt = failure, place
		}
	}
	if failures := x.projects.Failures(); len(failures) > 0 && (firstFailure == nil || failures[0].Place < failedAt) {
		return jsonvalue.NewNull(), parserkit.Problems{failures[0].Problem()}
	}
	return jsonvalue.NewNull(), firstFailure
}

// sessionHeader returns the header of the pi session file name under the
// home's .pi/agent/sessions (null when none is found) and the whole-file
// problems of the search, through the home's sessionIndex. Home.PathOf
// finds the sessions directory where the collection staged it, a link's
// target included, which climbing from the checkpoint would miss.
func (p *Parser) sessionHeader(artifact *input.Artifact, name string) (jsonvalue.Value, parserkit.Problems) {
	if artifact.Home == nil {
		return jsonvalue.NewNull(), nil
	}
	index, held := p.sessionIndexes[artifact.Home.DiskPath]
	if !held {
		sessions, _ := artifact.Home.PathOf(".pi/agent/sessions")
		index = p.listSessions(artifact, sessions)
		p.sessionIndexes[artifact.Home.DiskPath] = index
	}
	return index.header(name, p.Work)
}
