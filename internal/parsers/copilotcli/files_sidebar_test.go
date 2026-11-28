package copilotcli

import (
	"strings"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/parserkit"
)

func TestASessionDirectorySpelledInAnotherCaseTakesItsSidebarProject(t *testing.T) {
	const lower = "0a1b2c3d-aaaa-4bbb-8ccc-0123456789ab"
	sidebar := ".copilot/sidebar-sessions-state/" + strings.Repeat("a", 64) + ".json"
	for _, directory := range []string{lower, strings.ToUpper(lower)} {
		t.Run(directory, func(t *testing.T) {
			rel := ".copilot/session-state/" + directory + "/events.jsonl"
			rows := parseFiles(t, t.TempDir(), rel, map[string]string{
				rel:     `{"type":"user.message","data":{"content":"hi"}}` + "\n",
				sidebar: `{"cwd":"/srv/proj","sessionIds":["` + lower + `"]}`,
			}, parserkit.Options{})
			if len(rows) != 1 || rows[0].ProjectPath != "/srv/proj" || rows[0].SessionID != directory {
				t.Errorf("rows %+v, want one of session %s in /srv/proj", rows, directory)
			}
		})
	}
}
