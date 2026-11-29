package opencode

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/input"
	"github.com/seanthegeek/doubleagent/internal/jsonvalue"
	"github.com/seanthegeek/doubleagent/internal/osfile"
	"github.com/seanthegeek/doubleagent/internal/parserkit"
	"github.com/seanthegeek/doubleagent/internal/textlines"
	"github.com/seanthegeek/doubleagent/internal/timeline"
)

// sessionInEveryDirectory returns the session file of the first project
// directory in name order whose listing holds a regular file <id>.json
// that matches by same (its name against the id's), that decodes, and
// whether any directory's listing held such a file. A directory that
// cannot be listed holds none.
func sessionInEveryDirectory(directory, sessionID string, same func(string, string) bool) (jsonvalue.Value, bool) {
	sessions, _ := parserkit.DirectoryAt(&input.Artifact{}, directory)
	heldAny := false
	for _, project := range subdirectories(directory) {
		projectPath, ok := sessions.Child(project)
		if !ok {
			continue
		}
		entries, err := parserkit.ReadDir(projectPath)
		held := slices.IndexFunc(entries, func(entry os.DirEntry) bool {
			return same(entry.Name(), sessionID+".json") && entry.Type().IsRegular()
		})
		if err != nil || held < 0 {
			continue
		}
		heldAny = true
		candidate := filepath.Join(projectPath, entries[held].Name())
		if !parserkit.RegularFile(candidate) {
			continue
		}
		if decoded, ok := quietObject(nil, candidate, true); ok {
			return decoded, true
		}
	}
	return jsonvalue.NewNull(), heldAny
}

// sessionByEveryDirectory finds a session file by the rule stated on
// treeIndex.session, listing every project directory of the session
// directory in name order: the file spelled exactly as the id, and only
// when no directory holds that spelling, the file in another ASCII case.
func sessionByEveryDirectory(directory, sessionID string) jsonvalue.Value {
	exact := func(name, want string) bool { return name == want }
	if found, held := sessionInEveryDirectory(directory, sessionID, exact); held {
		return found
	}
	found, _ := sessionInEveryDirectory(directory, sessionID, textlines.EqualFoldASCII)
	return found
}

func TestTheSessionFileIsTheOneEveryProjectDirectoryInTurnWouldGive(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
	}{
		{"a name in one directory", map[string]string{"p1/s.json": `{"directory": "/one"}`}},
		{"a name in two directories is the first one's", map[string]string{
			"p1/s.json": `{"directory": "/first"}`, "p2/s.json": `{"directory": "/second"}`}},
		{"a name whose first file does not decode is the next one's", map[string]string{
			"p1/s.json": `{"directory": `, "p2/s.json": `[1]`, "p3/s.json": `{"directory": "/third"}`}},
		{"a directory of the name is passed over", map[string]string{
			"p1/s.json/inner.json": `{}`, "p2/s.json": `{"directory": "/file"}`}},
		{"a name no directory holds is null", map[string]string{"p1/other.json": `{}`, "p2/t.json": `{}`}},
		{"a name in another case is found", map[string]string{
			"p1/S.json": `{"directory": "/upper"}`, "p2/T.json": `{"directory": "/t"}`}},
		{"a name spelled exactly in a later directory comes before another case in an earlier one",
			map[string]string{"p1/S.json": `{"directory": "/upper"}`, "p2/s.json": `{"directory": "/lower"}`}},
		{"a name spelled exactly in an earlier directory comes before another case in a later one",
			map[string]string{"p1/s.json": `{"directory": "/lower"}`, "p2/S.json": `{"directory": "/upper"}`}},
		{"a name spelled exactly that does not decode is not passed over for another case", map[string]string{
			"p1/S.json": `{"directory": "/upper"}`, "p2/s.json": `[1]`}},
		{"directories in name order, not in the order made", map[string]string{
			"b/s.json": `{"directory": "/b"}`, "a/s.json": `{"directory": "/a"}`, "c/s.json": `{}`}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			directory := t.TempDir()
			for rel, text := range test.files {
				path := filepath.Join(directory, filepath.FromSlash(rel))
				if err := osfile.MkdirAll(filepath.Dir(path), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := osfile.WriteFile(path, []byte(text), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			index := newTreeIndex()
			for _, identifier := range []string{"s", "S", "t", "other", "absent"} {
				want := sessionByEveryDirectory(directory, identifier).JSON()
				if got := index.session(&input.Artifact{}, directory, identifier, parserkit.Work{}).JSON(); got != want {
					t.Errorf("session %s: got %s, want %s", identifier, got, want)
				}
			}
		})
	}
}

// Each message file names its session, so a session directory with as many
// project directories as there are sessions would cost their product if
// every lookup looked in every directory. A lookup looks only where the
// listings hold the file's name.
func TestFindingTheSessionFilesOfManySessionsIsLinear(t *testing.T) {
	const storage = ".local/share/opencode/storage"
	for _, sessions := range []int{10, 80} {
		t.Run(fmt.Sprintf("%d sessions beside %d empty project directories", sessions, sessions), func(t *testing.T) {
			files := map[string]string{storage + "/session/zz/ses_000.json": `{"directory": "/work/x"}`}
			for i := range sessions {
				files[fmt.Sprintf("%s/session/p%03d/.keep", storage, i)] = ``
				files[fmt.Sprintf("%s/message/s/msg_%03d.json", storage, i)] =
					fmt.Sprintf(`{"id": "msg_%03d", "sessionID": "ses_%03d", "role": "user"}`, i, i)
			}
			home := writeTree(t, files)
			collectedHome := &input.Home{DiskPath: home}
			subject := New()
			subject.Work = parserkit.CountingWork()
			for i := range sessions {
				rel := fmt.Sprintf("%s/message/s/msg_%03d.json", storage, i)
				artifact := &input.Artifact{DiskPath: filepath.Join(home, filepath.FromSlash(rel)), Rel: rel,
					Home: collectedHome}
				if err := subject.Parse(artifact, parserkit.Options{}, func(timeline.Row) {}); err != nil {
					t.Fatal(err)
				}
			}
			listings := subject.Work.Count("project directory listings")
			steps := subject.Work.Count("session file candidates")
			if listings != sessions+1 || steps != 1 {
				t.Errorf("%d listings and %d candidates looked at, want %d listings and 1 candidate",
					listings, steps, sessions+1)
			}
		})
	}
}

// Sessions and message files naming one project file that is not there
// look for it once for the home, however many name it; a project file
// that is there is read once whatever the count.
func TestAProjectFileThatCannotBeLookedAtIsLookedForOnce(t *testing.T) {
	tests := []struct {
		name         string
		present      bool
		failedLooks  int
		projectReads int
	}{
		{"a missing project file", false, 1, 0},
		{"a project file that is there", true, 0, 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			const sessions = 50
			files := map[string]string{}
			var rels []string
			for i := range sessions {
				session := fmt.Sprintf("%s/session/prj/ses_%d.json", spellingStorage, i)
				message := fmt.Sprintf("%s/message/ses_%d/m0.json", spellingStorage, i)
				files[session] = fmt.Sprintf(`{"id": "ses_%d", "projectID": "prj"}`, i)
				files[message] = fmt.Sprintf(`{"id": "m0", "sessionID": "ses_%d", "role": "user"}`, i)
				rels = append(rels, session, message)
			}
			// The project directory is there, so only the file itself is missing.
			files[spellingStorage+"/project/other.json"] = `{"worktree": "/work/other"}`
			if test.present {
				files[spellingStorage+"/project/prj.json"] = `{"worktree": "/work/prj"}`
			}
			_, work := parseRels(t, writeTree(t, files), rels)
			if looks := work.Count("failed side looks"); looks != test.failedLooks {
				t.Errorf("the project file's look failed %d times, want %d", looks, test.failedLooks)
			}
			if reads := work.Count("project file reads") + work.Count("quiet side reads"); reads != 2*test.projectReads {
				t.Errorf("the project file was read %d times, want %d", reads, 2*test.projectReads)
			}
		})
	}
}

// A message's session file is found whatever the ASCII case of its name
// against the message's sessionID, the listing being compared by bytes
// on every disk, a file spelled as the id coming before one in another
// case wherever each lies, and the rows keep the message's spelling of
// the id.
func TestASessionFileNamedInAnotherCaseGivesItsDirectory(t *testing.T) {
	tests := []struct {
		name, sessionID string
		files           map[string]string
		want            string
	}{
		{"a file spelled lower for an upper id", "ses_A", map[string]string{"p/ses_a": "/srv/proj"}, "/srv/proj"},
		{"a file spelled upper for a lower id", "ses_a", map[string]string{"p/ses_A": "/srv/proj"}, "/srv/proj"},
		{"a file spelled as the id", "ses_A", map[string]string{"p/ses_A": "/srv/proj"}, "/srv/proj"},
		{"the file spelled as the id after another case's directory", "ses_A",
			map[string]string{"p/ses_a": "/srv/lower", "q/ses_A": "/srv/exact"}, "/srv/exact"},
		{"the file spelled as the id before another case's directory", "ses_A",
			map[string]string{"p/ses_A": "/srv/exact", "q/ses_a": "/srv/lower"}, "/srv/exact"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			message := spellingStorage + "/message/" + test.sessionID + "/m1.json"
			tree := map[string]string{
				message:                              `{"id": "m1", "sessionID": "` + test.sessionID + `", "role": "user"}`,
				spellingStorage + "/part/m1/p1.json": `{"id": "p1", "messageID": "m1", "type": "text", "text": "hi"}`,
			}
			for file, directory := range test.files {
				tree[spellingStorage+"/session/"+file+".json"] = `{"directory": "` + directory + `"}`
			}
			home := writeTree(t, tree)
			artifact := &input.Artifact{DiskPath: filepath.Join(home, filepath.FromSlash(message)), Rel: message,
				Original: "/home/u/" + message, Home: &input.Home{DiskPath: home}}
			var rows []timeline.Row
			if err := New().Parse(artifact, parserkit.Options{}, func(row timeline.Row) {
				rows = append(rows, row)
			}); err != nil {
				t.Fatal(err)
			}
			if len(rows) != 1 || rows[0].Text != "hi" || rows[0].ProjectPath != test.want ||
				rows[0].SessionID != test.sessionID {
				t.Errorf("rows %+v, want one row hi of session %s in %s", rows, test.sessionID, test.want)
			}
		})
	}
}
