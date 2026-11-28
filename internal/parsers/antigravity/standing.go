package antigravity

import (
	"github.com/seanthegeek/doubleagent/internal/evidencepath"
	"github.com/seanthegeek/doubleagent/internal/input"
	"github.com/seanthegeek/doubleagent/internal/jsonvalue"
	"github.com/seanthegeek/doubleagent/internal/parserkit"
	"github.com/seanthegeek/doubleagent/internal/textlines"
	"github.com/seanthegeek/doubleagent/internal/timeline"
	"github.com/seanthegeek/doubleagent/internal/timeutil"
)

// history emits one user row per prompt of the CLI's history.jsonl.
func (p *Parser) history(artifact *input.Artifact, emit parserkit.Emit) {
	var problems parserkit.Problems
	for number, record := range parserkit.JSONLines(artifact.DiskPath, &problems) {
		row := p.BaseRow(artifact)
		row.SourceLine = number
		row.TimestampUTC = timeutil.FromValue(record.Get("timestamp"))
		row.ProjectPath = evidencepath.FileURIPath(parserkit.Text(record.Get("workspace")))
		row.SessionID = parserkit.Text(record.Get("conversationId"))
		row.TurnType = timeline.TurnUser
		row.Text = timeline.CompactValue(record.Get("display"))
		emit(row)
	}
	parserkit.EmitAll(emit, p.ErrorRows(artifact, problems, "", ""))
}

// entry is one permission entry of a standing file: its key, its value and
// the project it concerns.
type entry struct {
	key     string
	value   jsonvalue.Value
	project string
}

// listEntries returns an entry per item of an array, none for anything
// else; a list present but not an array adds a problem naming key.
func listEntries(key string, list jsonvalue.Value, project string, problems *parserkit.Problems) []entry {
	var out []entry
	for _, value := range parserkit.ArrayMember(list, key, 0, problems) {
		out = append(out, entry{key, value, project})
	}
	return out
}

// configEntries returns the permission entries of .gemini/config/config.json.
func configEntries(document jsonvalue.Value, problems *parserkit.Problems) []entry {
	settings := parserkit.ObjectOrEmptyMember(document.Get("userSettings"), "userSettings", 0, problems)
	grants := parserkit.ObjectOrEmptyMember(settings.Get("globalPermissionGrants"),
		"userSettings.globalPermissionGrants", 0, problems)
	out := listEntries("userSettings.globalPermissionGrants.allow", grants.Get("allow"), "", problems)
	out = append(out, listEntries("userSettings.globalPermissionGrants.deny", grants.Get("deny"), "", problems)...)
	for _, key := range []string{"permissionGrantsV2Migrated", "sandboxEnabledAtV2Migration"} {
		if value, ok := settings.Lookup(key); ok {
			out = append(out, entry{"userSettings." + key, value, ""})
		}
	}
	for _, member := range parserkit.ObjectMember(document.Get("sidecars"), "sidecars", 0, problems) {
		key := "sidecars." + member.Key
		sidecar := parserkit.ObjectOrEmptyMember(member.Value, key, 0, problems)
		if value, ok := sidecar.Lookup("enabled"); ok {
			out = append(out, entry{key + ".enabled", value, ""})
		}
		resolved := parserkit.ObjectOrEmptyMember(sidecar.Get("resolvedPermissions"), key+".resolvedPermissions", 0,
			problems)
		out = append(out, listEntries(key+".resolvedPermissions.accessGrants", resolved.Get("accessGrants"), "",
			problems)...)
	}
	return out
}

// projectFolder returns the first folder a project file names, or "".
func projectFolder(document jsonvalue.Value) string {
	for _, resource := range document.Get("projectResources").Get("resources").Items() {
		if uri := resource.Get("folderUri"); uri.IsString() && uri.StringValue() != "" {
			return evidencepath.FileURIPath(uri.StringValue())
		}
	}
	return ""
}

// projectEntries returns the permission entries of a project file, each
// with the project's first folder.
func projectEntries(document jsonvalue.Value, problems *parserkit.Problems) []entry {
	folder := projectFolder(document)
	grants := parserkit.ObjectOrEmptyMember(document.Get("permissionGrants"), "permissionGrants", 0, problems)
	inner := parserkit.ObjectOrEmptyMember(grants.Get("permissionGrants"), "permissionGrants.permissionGrants", 0,
		problems)
	out := listEntries("permissionGrants.permissionGrants.allow", inner.Get("allow"), folder, problems)
	out = append(out, listEntries("permissionGrants.permissionGrants.deny", inner.Get("deny"), folder, problems)...)
	if value, ok := grants.Lookup("v2Migrated"); ok {
		out = append(out, entry{"permissionGrants.v2Migrated", value, folder})
	}
	return out
}

// standingEntries returns the permission entries of a standing file of any
// of the four kinds.
func standingEntries(rel string, document jsonvalue.Value, problems *parserkit.Problems) []entry {
	switch {
	case textlines.EqualFoldASCII(rel, configRel):
		return configEntries(document, problems)
	case projectPattern.MatchString(rel):
		return projectEntries(document, problems)
	case sidecarPattern.MatchString(rel):
		permissions := parserkit.ObjectOrEmptyMember(document.Get("agent_permissions"), "agent_permissions", 0,
			problems)
		return listEntries("agent_permissions.access_grants", permissions.Get("access_grants"), "", problems)
	case textlines.EqualFoldASCII(rel, cliSettingsRel):
		permissions := parserkit.ObjectOrEmptyMember(document.Get("permissions"), "permissions", 0, problems)
		out := listEntries("permissions.allow", permissions.Get("allow"), "", problems)
		out = append(out, listEntries("permissions.deny", permissions.Get("deny"), "", problems)...)
		for _, value := range parserkit.ArrayMember(document.Get("trustedWorkspaces"), "trustedWorkspaces", 0, problems) {
			path := ""
			if value.IsString() {
				path = evidencepath.FileURIPath(value.StringValue())
			}
			shown := value
			if path != "" {
				shown = jsonvalue.NewString(path)
			}
			out = append(out, entry{"trustedWorkspace", shown, path})
		}
		return out
	}
	return nil
}

// standing emits a "permission setting:" row per permission entry of a
// standing permission file, at the file's modification time, then a
// problem row, with no time and a project file's folder, per member that
// is not of the kind the format gives it.
func (p *Parser) standing(artifact *input.Artifact, emit parserkit.Emit) {
	var problems parserkit.Problems
	content, ok := parserkit.FileBytes(artifact.DiskPath, &problems)
	if !ok {
		parserkit.EmitAll(emit, p.ErrorRows(artifact, problems, "", ""))
		return
	}
	document, err := parserkit.DecodeJSON(artifact, textlines.ValidUTF8(content))
	if err != nil || !document.IsObject() {
		emit(p.ProblemRow(artifact, "unreadable "+artifact.Rel))
		return
	}
	mtime := parserkit.FileMtime(artifact)
	entries := standingEntries(artifact.Rel, document, &problems)
	// The entries of a list share its key, a sidecar's name in it.
	carried := parserkit.NewCarried(artifact)
	for i, found := range entries {
		row := p.SystemRow(artifact, timeline.Compact("permission setting: "+carried.Cut("settings key", found.key)+"="+
			parserkit.SettingValue(found.value)+" (from "+artifact.Rel+", file mtime)"))
		row.SourceLine, row.TimestampUTC, row.ProjectPath = i+1, mtime, found.project
		emit(row)
	}
	carried.Report(0, &problems)
	project := ""
	if projectPattern.MatchString(artifact.Rel) {
		project = projectFolder(document)
	}
	parserkit.EmitAll(emit, p.ErrorRows(artifact, problems, "", project))
}
