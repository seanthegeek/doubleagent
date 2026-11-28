package claudedesktop

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/input"
	"github.com/seanthegeek/doubleagent/internal/osfile"
	"github.com/seanthegeek/doubleagent/internal/parserkit"
)

// writeText writes text at rel under root, making its directories.
func writeText(t *testing.T, root, rel, text string) {
	t.Helper()
	writeEmpty(t, root, rel)
	if err := osfile.WriteFile(filepath.Join(root, filepath.FromSlash(rel)), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestAnOrgDirIsListedOnceForEveryShortNamedSessionDir(t *testing.T) {
	for _, n := range []int{20, 40} {
		t.Run(fmt.Sprintf("%d short-named session dirs", n), func(t *testing.T) {
			home := t.TempDir()
			for i := range n {
				short := fmt.Sprintf("%08x", i)
				writeEmpty(t, home, cowork+"/"+short+"/audit.jsonl")
				writeText(t, home, cowork+"/local_"+short+"-1111-4222-8333-444444444444.json",
					`{"title": "`+short+`"}`)
			}
			subject := New()
			subject.Work = parserkit.CountingWork()
			for i := range n {
				short := fmt.Sprintf("%08x", i)
				record, found := subject.sessionRecord(&input.Artifact{Home: &input.Home{DiskPath: home}}, cowork+"/"+short)
				if !found || record.Get("title").Text() != short {
					t.Fatalf("session dir %s: got %v, %v", short, record, found)
				}
			}
			if listings := subject.Work.Count("org directory listings"); listings != 1 {
				t.Errorf("%d session dirs made %d listings of their org dir, want 1", n, listings)
			}
		})
	}
}

func TestAShortNameTakesTheFirstOfItsRecordsByName(t *testing.T) {
	first, second := "local_c0c0c0c0-0000-4000-8000-000000000000", "local_c0c0c0c0-ffff-4fff-8fff-ffffffffffff"
	next := "local_c0c0c0c1-1111-4222-8333-444444444444"
	tests := []struct {
		name           string
		records        map[string]string
		want, wantNext string
	}{
		{"two records of one short name", map[string]string{first: `{"title": "first"}`,
			second: `{"title": "second"}`}, "first", ""},
		{"the first is not an object", map[string]string{first: `[1]`, second: `{"title": "second"}`},
			"second", ""},
		{"a name of the prefix that is no session's", map[string]string{"local_c0c0c0c0-x": `{"title": "x"}`,
			second: `{"title": "second"}`}, "second", ""},
		{"each short name its own record", map[string]string{first: `{"title": "first"}`,
			next: `{"title": "next"}`}, "first", "next"},
		{"a record of the other short name only", map[string]string{next: `{"title": "next"}`}, "", "next"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			home := t.TempDir()
			writeEmpty(t, home, cowork+"/c0c0c0c0/audit.jsonl")
			writeEmpty(t, home, cowork+"/c0c0c0c1/audit.jsonl")
			for name, text := range test.records {
				writeText(t, home, cowork+"/"+name+".json", text)
			}
			subject := New()
			for short, want := range map[string]string{"c0c0c0c0": test.want, "c0c0c0c1": test.wantNext} {
				record, _ := subject.sessionRecord(&input.Artifact{Home: &input.Home{DiskPath: home}}, cowork+"/"+short)
				if got := record.Get("title").Text(); got != want {
					t.Errorf("%s: got %q, want %q", short, got, want)
				}
			}
		})
	}
}

func TestAShortNameFindsItsRecordInAnyASCIICase(t *testing.T) {
	tests := []struct{ name, sessionDir, record string }{
		{"a raised session dir", "ABCDEF12", "local_abcdef12-1111-4222-8333-444444444444"},
		{"a raised record", "abcdef12", "local_ABCDEF12-1111-4222-8333-444444444444"},
		{"one spelling", "abcdef12", "local_abcdef12-1111-4222-8333-444444444444"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			home := t.TempDir()
			writeEmpty(t, home, cowork+"/"+test.sessionDir+"/audit.jsonl")
			writeText(t, home, cowork+"/"+test.record+".json", `{"title": "found"}`)
			record, found := New().sessionRecord(&input.Artifact{Home: &input.Home{DiskPath: home}},
				cowork+"/"+test.sessionDir)
			if !found || record.Get("title").Text() != "found" {
				t.Errorf("got %v, %v, want the record", record, found)
			}
		})
	}
}

func TestAShortNamesCandidatesComeOwnSpellingFirstThenTheOtherOrgBeforeAgent(t *testing.T) {
	upper, lower := "local_ABCDEF12-1111-4222-8333-444444444444", "local_abcdef12-1111-4222-8333-444444444444"
	mixed, lowerLater := "local_AbCdEf12-1111-4222-8333-444444444444", "local_abcdef12-ffff-4fff-8fff-ffffffffffff"
	tests := []struct {
		name    string
		session string
		lists   [][]string
		want    []shortCandidate
	}{
		{"both spellings in the org dir, lower dir", "abcdef12", [][]string{{upper, lower}},
			[]shortCandidate{{0, lower}, {0, upper}}},
		{"both spellings in the org dir, upper dir", "ABCDEF12", [][]string{{upper, lower}},
			[]shortCandidate{{0, upper}, {0, lower}}},
		{"upper in the org dir and lower in agent/, lower dir", "abcdef12", [][]string{{upper}, {lower}},
			[]shortCandidate{{1, lower}, {0, upper}}},
		{"upper in the org dir and lower in agent/, upper dir", "ABCDEF12", [][]string{{upper}, {lower}},
			[]shortCandidate{{0, upper}, {1, lower}}},
		{"lower in the org dir and upper in agent/, lower dir", "abcdef12", [][]string{{lower}, {upper}},
			[]shortCandidate{{0, lower}, {1, upper}}},
		{"lower in the org dir and upper in agent/, upper dir", "ABCDEF12", [][]string{{lower}, {upper}},
			[]shortCandidate{{1, upper}, {0, lower}}},
		{"only the other spelling, in the org dir", "abcdef12", [][]string{{upper}, nil},
			[]shortCandidate{{0, upper}}},
		{"only the other spelling, in agent/", "abcdef12", [][]string{nil, {upper}},
			[]shortCandidate{{1, upper}}},
		{"each group keeps its sorted order", "abcdef12",
			[][]string{{upper, mixed, lower, lowerLater}, {upper, lower}},
			[]shortCandidate{{0, lower}, {0, lowerLater}, {1, lower}, {0, upper}, {0, mixed}, {1, upper}}},
		{"no names", "abcdef12", [][]string{nil, nil}, nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if got := shortCandidates(test.session, test.lists); !slices.Equal(got, test.want) {
				t.Errorf("got %v, want %v", got, test.want)
			}
		})
	}
}

// holdsTwoSpellings reports whether the disk under root keeps two names that
// differ only in case apart.
func holdsTwoSpellings(t *testing.T, root string) bool {
	t.Helper()
	writeText(t, root, "probe/Name", "upper")
	writeText(t, root, "probe/name", "lower")
	data, err := os.ReadFile(filepath.Join(root, "probe", "Name"))
	return err == nil && string(data) == "upper"
}

// writeRecords writes each named record under the org dir as an object
// holding its title, or the text "[1]" as given.
func writeRecords(t *testing.T, home string, records map[string]string) {
	t.Helper()
	for name, title := range records {
		text := `{"title": "` + title + `"}`
		if title == "[1]" {
			text = title
		}
		writeText(t, home, cowork+"/"+name+".json", text)
	}
}

func TestAShortNamedSessionDirTriesItsOwnSpellingFirstThenTheOther(t *testing.T) {
	upper, lower := "local_ABCDEF12-1111-4222-8333-444444444444", "local_abcdef12-1111-4222-8333-444444444444"
	twoSpellings := holdsTwoSpellings(t, t.TempDir())
	tests := []struct {
		name          string
		records       map[string]string
		sessionDirs   map[string]string
		needsTwoNames bool
	}{
		{"both spellings in the org dir each take their own",
			map[string]string{upper: "upper", lower: "lower"},
			map[string]string{"ABCDEF12": "upper", "abcdef12": "lower"}, true},
		{"upper in the org dir and lower in agent/ each take their own",
			map[string]string{upper: "upper", "agent/" + lower: "lower"},
			map[string]string{"ABCDEF12": "upper", "abcdef12": "lower"}, true},
		{"lower in the org dir and upper in agent/ each take their own",
			map[string]string{lower: "lower", "agent/" + upper: "upper"},
			map[string]string{"ABCDEF12": "upper", "abcdef12": "lower"}, true},
		{"a lower dir takes the only record, upper, in the org dir",
			map[string]string{upper: "upper"}, map[string]string{"abcdef12": "upper"}, false},
		{"an upper dir takes the only record, lower, in the org dir",
			map[string]string{lower: "lower"}, map[string]string{"ABCDEF12": "lower"}, false},
		{"a lower dir takes the only record, upper, in agent/",
			map[string]string{"agent/" + upper: "upper"}, map[string]string{"abcdef12": "upper"}, false},
		{"an own-spelled name with a stem of no session passes to the other spelling",
			map[string]string{"local_abcdef12-notes": "notes", upper: "upper"},
			map[string]string{"abcdef12": "upper"}, false},
		{"an own-spelled record that is no object passes to the other spelling",
			map[string]string{lower: "[1]", upper: "upper"}, map[string]string{"abcdef12": "upper"}, true},
		{"an own-spelled record that is no object passes to the other spelling in agent/",
			map[string]string{lower: "[1]", "agent/" + upper: "upper"}, map[string]string{"abcdef12": "upper"}, false},
		{"an own-spelled record in agent/ comes before the other spelling in the org dir",
			map[string]string{upper: "upper", "agent/" + lower: "agent"}, map[string]string{"abcdef12": "agent"}, false},
		{"an own-spelled record in agent/ comes before an own-spelled one that is no object",
			map[string]string{lower: "[1]", upper: "upper", "agent/" + lower: "agent"},
			map[string]string{"abcdef12": "agent"}, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if test.needsTwoNames && !twoSpellings {
				t.Skip("this disk holds no two names that differ only in case")
			}
			home := t.TempDir()
			writeRecords(t, home, test.records)
			for sessionDir := range test.sessionDirs {
				writeEmpty(t, home, cowork+"/"+sessionDir+"/audit.jsonl")
			}
			subject := New()
			for sessionDir, want := range test.sessionDirs {
				record, _ := subject.sessionRecord(&input.Artifact{Home: &input.Home{DiskPath: home}}, cowork+"/"+sessionDir)
				if got := record.Get("title").Text(); got != want {
					t.Errorf("%s: got %q, want %q", sessionDir, got, want)
				}
			}
		})
	}
}
