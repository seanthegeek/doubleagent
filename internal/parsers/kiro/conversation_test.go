package kiro

import "testing"

func TestAnExportsProjectIsTheFirstEntrysWorkingDirectory(t *testing.T) {
	entry := func(user string) string {
		return `{"user": ` + user + `, "assistant": {"Response": {"content": "ok"}}}`
	}
	state := func(cwd string) string {
		return `{"env_context": {"env_state": {"current_working_directory": ` + cwd + `}}}`
	}
	tests := []struct{ name, history, want string }{
		{"a set directory", entry(state(`"/srv/proj"`)), "/srv/proj"},
		{"no user", `{"assistant": {"Response": {"content": "ok"}}}`, ""},
		{"a user that is a string", entry(`"u"`), ""},
		{"an env_context that is a string", entry(`{"env_context": "x"}`), ""},
		{"an env_state that is absent", entry(`{"env_context": {}}`), ""},
		{"an env_state that is a string", entry(`{"env_context": {"env_state": "x"}}`), ""},
		{"an empty directory", entry(state(`""`)), ""},
		{"a null directory", entry(state(`null`)), ""},
		{"an empty directory, then a set one", entry(state(`""`)) + ", " + entry(state(`"/srv/b"`)), "/srv/b"},
		{"a missing one, then a set one", entry(`{}`) + ", " + entry(state(`"/srv/b"`)), "/srv/b"},
		{"a number", entry(state(`7`)), "7"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rows := exportRows(t, `{"conversation_id": "c", "history": [`+test.history+`]}`)
			if len(rows) == 0 {
				t.Fatal("no rows")
			}
			for _, row := range rows {
				if row.ProjectPath != test.want {
					t.Errorf("row %q has project %q, want %q", row.Text, row.ProjectPath, test.want)
				}
			}
		})
	}
}
