package musecode

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/input"
	"github.com/seanthegeek/doubleagent/internal/jsonvalue"
	"github.com/seanthegeek/doubleagent/internal/osfile"
	"github.com/seanthegeek/doubleagent/internal/parserkit"
	"github.com/seanthegeek/doubleagent/internal/timeline"
)

// branchRecord returns a session.workspace_branch.observed line whose
// reference has the given kind and name.
func branchRecord(kind, name string) string {
	return sessionLog("session.workspace_branch.observed", `{"kind": "workspace_branch", "record": {`+
		`"workspace_root": "/srv/proj", "vcs": "git", "commit": "0123456789ab", "reference": {"kind": "`+
		kind+`", "name": "`+name+`"}}}`)
}

// nameRecord returns a session.name.changed line naming the session name.
func nameRecord(name string) string {
	return sessionLog("session.name.changed", `{"new_name": "`+name+`"}`)
}

// metadataRecord is a session metadata line naming the workspace root.
var metadataRecord = sessionLog("runtime.session.metadata", `{"kind": "metadata", "record": {"workspace_root": "/srv/proj"}}`)

// namedRows writes each log at its path under a new home, parses the last
// one and returns its "session name:" rows.
func namedRows(t *testing.T, logs [][2]string) []timeline.Row {
	t.Helper()
	home := t.TempDir()
	var artifact *input.Artifact
	for _, log := range logs {
		path := filepath.Join(home, filepath.FromSlash(log[0]))
		if err := osfile.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := osfile.WriteFile(path, []byte(log[1]), 0o600); err != nil {
			t.Fatal(err)
		}
		artifact = &input.Artifact{DiskPath: path, Original: "/h/" + log[0], Rel: log[0], Agent: "musecode",
			Home: &input.Home{DiskPath: home}, Manifest: jsonvalue.NewNull()}
	}
	var rows []timeline.Row
	emit := func(row timeline.Row) {
		if row.TurnType == timeline.TurnSystem && strings.HasPrefix(row.Text, "session name: ") {
			rows = append(rows, row)
		}
	}
	if err := New().Parse(artifact, parserkit.Options{}, emit); err != nil {
		t.Fatal(err)
	}
	return rows
}

// branchesOf returns the git_branch of each "session name:" row namedRows
// gives.
func branchesOf(t *testing.T, logs [][2]string) []string {
	t.Helper()
	var branches []string
	for _, row := range namedRows(t, logs) {
		branches = append(branches, row.GitBranch)
	}
	return branches
}

func TestARowCarriesTheBranchOfTheLatestBranchRecordBeforeIt(t *testing.T) {
	log := metadataRecord + nameRecord("before") + branchRecord("branch", "main") + nameRecord("on-main") +
		branchRecord("commit", "0123456789ab") + nameRecord("detached") + branchRecord("branch", "dev") +
		nameRecord("on-dev")
	got := branchesOf(t, [][2]string{{sessionRel, log}})
	if want := []string{"", "main", "", "dev"}; !slices.Equal(got, want) {
		t.Errorf("branches %q, want %q", got, want)
	}
}

func TestASubagentTakesTheBranchItsParentEndsOn(t *testing.T) {
	subagentRel := filepath.ToSlash(filepath.Join(filepath.Dir(sessionRel), "subagent", "a1", "session.jsonl"))
	tests := []struct {
		name, parent string
		want         []string
	}{
		{"a parent that ends on a branch", metadataRecord + branchRecord("commit", "0123456789ab") +
			branchRecord("branch", "main"), []string{"main", "main"}},
		{"a parent that ends on a detached head", metadataRecord + branchRecord("branch", "main") +
			branchRecord("commit", "0123456789ab"), []string{"", ""}},
		{"a parent with no branch record", metadataRecord, []string{"", ""}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			child := nameRecord("first") + nameRecord("second")
			got := branchesOf(t, [][2]string{{sessionRel, test.parent}, {subagentRel, child}})
			if !slices.Equal(got, test.want) {
				t.Errorf("branches %q, want %q", got, test.want)
			}
		})
	}
}

func TestASubagentTakesTheProjectItsParentNamesPastLineTwoThousand(t *testing.T) {
	subagentRel := filepath.ToSlash(filepath.Join(filepath.Dir(sessionRel), "subagent", "a1", "session.jsonl"))
	parent := strings.Repeat(nameRecord("parent"), 2000) + metadataRecord + branchRecord("branch", "main")
	rows := namedRows(t, [][2]string{{sessionRel, parent}, {subagentRel, nameRecord("child")}})
	if len(rows) != 1 || rows[0].ProjectPath != "/srv/proj" || rows[0].GitBranch != "main" {
		t.Errorf("rows %+v, want one with project /srv/proj and branch main", rows)
	}
}
