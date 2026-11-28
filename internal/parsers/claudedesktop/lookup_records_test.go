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

func TestAShortNameTakesTheRecordsSpelledAsItIsBeforeOthers(t *testing.T) {
	upper, lower := "local_ABCDEF12-1111-4222-8333-444444444444", "local_abcdef12-1111-4222-8333-444444444444"
	other := "local_AbCdEf12-1111-4222-8333-444444444444"
	tests := []struct {
		name    string
		entries []string
		session string
		want    []string
	}{
		{"both spellings, lower dir", []string{upper, lower}, "abcdef12", []string{lower}},
		{"both spellings, upper dir", []string{upper, lower}, "ABCDEF12", []string{upper}},
		{"only the other spelling", []string{upper}, "abcdef12", []string{upper}},
		{"neither spelling", []string{upper, other}, "abcdef12", []string{upper, other}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if got := spelledAs(test.entries, test.session); !slices.Equal(got, test.want) {
				t.Errorf("got %v, want %v", got, test.want)
			}
		})
	}
}

func TestTwoSessionDirsDifferingInCaseTakeEachOthersNoRecord(t *testing.T) {
	home := t.TempDir()
	upper, lower := "local_ABCDEF12-1111-4222-8333-444444444444", "local_abcdef12-1111-4222-8333-444444444444"
	writeEmpty(t, home, cowork+"/ABCDEF12/audit.jsonl")
	writeText(t, home, cowork+"/"+upper+".json", `{"title": "upper"}`)
	writeEmpty(t, home, cowork+"/abcdef12/audit.jsonl")
	writeText(t, home, cowork+"/"+lower+".json", `{"title": "lower"}`)
	data, err := os.ReadFile(filepath.Join(home, filepath.FromSlash(cowork), upper+".json"))
	if err != nil || string(data) != `{"title": "upper"}` {
		t.Skip("this disk holds no two names that differ only in case")
	}
	subject := New()
	for session, want := range map[string]string{"ABCDEF12": "upper", "abcdef12": "lower"} {
		record, _ := subject.sessionRecord(&input.Artifact{Home: &input.Home{DiskPath: home}}, cowork+"/"+session)
		if got := record.Get("title").Text(); got != want {
			t.Errorf("%s: got %q, want %q", session, got, want)
		}
	}
}
