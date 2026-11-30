package users

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"

	"golang.org/x/sys/windows"

	"github.com/seanthegeek/doubleagent/internal/fsmeta"
	"github.com/seanthegeek/doubleagent/internal/syspath"
)

// fakeProfiles is a profileReader that returns a fixed list.
type fakeProfiles []Profile

// Profiles returns the fixed list.
func (fake fakeProfiles) Profiles() []Profile { return fake }

// writeTree creates the directories and empty files under a fresh root and
// returns the root in canonical form, spelled as the disk holds it, so
// respelled profile paths keep it as their prefix.
func writeTree(t *testing.T, dirs, files []string) string {
	t.Helper()
	root := t.TempDir()
	for _, dir := range dirs {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range files {
		if err := os.WriteFile(filepath.Join(root, file), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return fsmeta.OnDiskPath("", syspath.FromNative(root))
}

// profilesUnder turns "SID=relative/path" entries into profiles under root.
func profilesUnder(root string, entries ...string) fakeProfiles {
	var profiles fakeProfiles
	for _, entry := range entries {
		securityID, relative, _ := strings.Cut(entry, "=")
		path := root + "/" + relative
		profiles = append(profiles, Profile{securityID, leaf(path), path})
	}
	return profiles
}

// A findCase is a tree, the profiles the registry lists, the -u list, and the
// homes and skipped profiles find reports for them.
type findCase struct {
	name     string
	dirs     []string
	files    []string
	profiles []string
	image    bool
	filter   string
	homes    []string
	skipped  []string
}

// findCases returns the cases of TestFind about which profiles and homes are
// listed, and in what order.
func findCases() []findCase {
	return []findCase{
		{
			name:     "profiles come first, then the Users and home directories",
			dirs:     []string{"Users/alice", "Users/bob", "home/carol", "srv/dave"},
			profiles: []string{"S-1-5-21-1=srv/dave"},
			homes:    []string{"dave:/srv/dave", "alice:/Users/alice", "bob:/Users/bob", "carol:/home/carol"},
		},
		{
			name:     "a ProfileList path in another case takes the disk's spelling and is one home",
			dirs:     []string{"Users/alice"},
			profiles: []string{"S-1-5-21-1=Users/ALICE"},
			homes:    []string{"ALICE:/Users/alice"},
		},
		{
			name:     "a ProfileList path differing in an accented letter's case is one home",
			dirs:     []string{"Users/\u00e9mile"},
			profiles: []string{"S-1-5-21-1=Users/\u00c9mile"},
			homes:    []string{"\u00c9mile:/Users/\u00e9mile"},
		},
		{
			name:  "dotless-i img beside img is a second home, as NTFS keeps the two apart",
			dirs:  []string{"Users/img", "Users/\u0131mg"},
			image: true,
			homes: []string{"img:/Users/img", "\u0131mg:/Users/\u0131mg"},
		},
		{
			name:   "the -u list ignores the case of an accented letter",
			dirs:   []string{"Users/\u00e9mile", "Users/bob"},
			filter: "\u00c9MILE",
			homes:  []string{"\u00e9mile:/Users/\u00e9mile"},
		},
		{
			name:     "system and service profiles are dropped",
			dirs:     []string{"Users/Public", "Users/default", "Users/All Users", "Users/UMFD-0", "Users/DWM-2", "Users/alice"},
			profiles: []string{"S-1-5-18=Users/Default User", "S-1-5-21-1=Users/Temp.WIN"},
			homes:    []string{"alice:/Users/alice"},
		},
	}
}

// findFilterCases returns the cases of TestFind about the -u list, about
// candidates that are files or gone, and about an image.
func findFilterCases() []findCase {
	return []findCase{
		{
			name:   "the -u list ignores case and empty items",
			dirs:   []string{"Users/alice", "Users/bob"},
			filter: "ALICE,,nobody",
			homes:  []string{"alice:/Users/alice"},
		},
		{
			name:   "a -u list naming nobody keeps nobody",
			dirs:   []string{"Users/alice"},
			filter: ",",
		},
		{
			name:     "a candidate that is a file is dropped without a trace",
			dirs:     []string{"Users/alice"},
			files:    []string{"Users/afile"},
			profiles: []string{"S-1-5-21-1=Users/afile"},
			homes:    []string{"alice:/Users/alice"},
		},
		{
			name:     "a profile directory that is gone is skipped once, not denied",
			profiles: []string{"S-1-5-21-1=gone/ghost", "S-1-5-21-2=gone/GHOST"},
			skipped:  []string{"gone/ghost:false"},
		},
		{
			name:  "an image looks under home before Users, and at root and var/root",
			dirs:  []string{"Users/b", "home/a", "root", "var/root", "usr/home/c", "export/home/d"},
			image: true,
			homes: []string{"a:/home/a", "b:/Users/b", "root:/root", "root:/var/root",
				"c:/usr/home/c", "d:/export/home/d"},
		},
		{
			name:  "an image skips a profile under Users by its name, and keeps it under home",
			dirs:  []string{"Users/Shared", "Users/TEMP", "home/shared", "home/temp"},
			image: true,
			homes: []string{"shared:/home/shared", "temp:/home/temp"},
		},
		{
			name:     "a live run skips a profile by its name under any parent",
			dirs:     []string{"Users/alice", "home/shared", "home/temp"},
			profiles: []string{"S-1-5-21-1=Users/alice"},
			homes:    []string{"alice:/Users/alice"},
		},
	}
}

// boolText returns value as the word true or false.
func boolText(value bool) string {
	if value {
		return "true"
	}
	return "false"
}

func TestFind(t *testing.T) {
	for _, testCase := range slices.Concat(findCases(), findFilterCases()) {
		t.Run(testCase.name, func(t *testing.T) {
			root := writeTree(t, testCase.dirs, testCase.files)
			var reader profileReader = profilesUnder(root, testCase.profiles...)
			if testCase.image {
				reader = nil
			}
			report := find(t.Context(), reader, root, testCase.filter, nil, nil, nil)
			var homes, skipped []string
			for _, home := range report.Homes {
				homes = append(homes, home.User+":"+strings.TrimPrefix(home.Path, root))
			}
			for _, entry := range report.Skipped {
				skipped = append(skipped, strings.TrimPrefix(entry.Path, root+"/")+":"+boolText(entry.Denied))
			}
			if !reflect.DeepEqual(homes, testCase.homes) {
				t.Errorf("homes = %v, want %v", homes, testCase.homes)
			}
			if !reflect.DeepEqual(skipped, testCase.skipped) {
				t.Errorf("skipped = %v, want %v", skipped, testCase.skipped)
			}
			if testCase.image {
				return
			}
			var wantProfiles []Profile
			for _, profile := range reader.(fakeProfiles) {
				profile.Path = fsmeta.OnDiskPath("", profile.Path)
				wantProfiles = append(wantProfiles, profile)
			}
			if !reflect.DeepEqual(report.Profiles, wantProfiles) {
				t.Errorf("Profiles = %v, want every entry of the reader in order, respelled",
					report.Profiles)
			}
		})
	}
}

func TestSkippedReasonNamesTheNativePath(t *testing.T) {
	root := writeTree(t, nil, nil)
	missing := root + "/gone/ghost"
	report := find(t.Context(), profilesUnder(root, "S-1-5-21-1=gone/ghost"), root, "", nil, nil, nil)
	if len(report.Skipped) != 1 {
		t.Fatalf("Skipped = %v, want one entry", report.Skipped)
	}
	got := report.Skipped[0]
	if got.Path != missing || got.Denied || !strings.Contains(got.Reason, syspath.ToNative(missing)) {
		t.Errorf("Skipped = %+v, want path %q, not denied, a reason naming %q",
			got, missing, syspath.ToNative(missing))
	}
}

// utf16Pointer returns text as a NUL-terminated UTF-16 string.
func utf16Pointer(t *testing.T, text string) *uint16 {
	t.Helper()
	pointer, err := windows.UTF16PtrFromString(text)
	if err != nil {
		t.Fatal(err)
	}
	return pointer
}

// allowUnprivilegedCreate is SYMBOLIC_LINK_FLAG_ALLOW_UNPRIVILEGED_CREATE,
// which golang.org/x/sys does not define: it lets an account in developer
// mode create a symlink without the privilege.
const allowUnprivilegedCreate = 0x2

// mountPointData lays out a REPARSE_DATA_BUFFER holding a mount-point
// (junction) reparse buffer: the tag, the data length, a reserved word, the
// offsets and lengths in bytes of the two names, then the substitute name
// the system follows and the print name shown to people, each ending in NUL.
func mountPointData(substitute, printName string) []byte {
	substituteText := utf16.Encode([]rune(substitute))
	printText := utf16.Encode([]rune(printName))
	names := make([]uint16, 0, len(substituteText)+len(printText)+2)
	names = append(append(names, substituteText...), 0)
	names = append(append(names, printText...), 0)
	substituteBytes := uint16(2 * len(substituteText))
	data := binary.LittleEndian.AppendUint32(nil, windows.IO_REPARSE_TAG_MOUNT_POINT)
	data = binary.LittleEndian.AppendUint16(data, uint16(8+2*len(names)))
	data = binary.LittleEndian.AppendUint16(data, 0)
	data = binary.LittleEndian.AppendUint16(data, 0)
	data = binary.LittleEndian.AppendUint16(data, substituteBytes)
	data = binary.LittleEndian.AppendUint16(data, substituteBytes+2)
	data = binary.LittleEndian.AppendUint16(data, uint16(2*len(printText)))
	for _, unit := range names {
		data = binary.LittleEndian.AppendUint16(data, unit)
	}
	return data
}

// makeJunction makes link a junction to the directory target, both
// canonical, by setting on a new empty directory the mount-point reparse
// data mklink /J writes. target need not exist.
func makeJunction(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Mkdir(syspath.ToNative(link), 0o755); err != nil {
		t.Fatal(err)
	}
	handle, err := windows.CreateFile(utf16Pointer(t, syspath.ToNative(link)), windows.GENERIC_WRITE,
		0, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(handle)
	native := syspath.ToNative(target)
	data := mountPointData(`\??\`+native+`\`, native)
	var returned uint32
	err = windows.DeviceIoControl(handle, windows.FSCTL_SET_REPARSE_POINT, &data[0],
		uint32(len(data)), nil, 0, &returned, nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestFindJudgesALinkByItsOwnAttributes(t *testing.T) {
	cases := []struct {
		name, target string
		homes        []Home
	}{
		{"a junction to a directory that is gone is a home", "absent",
			[]Home{{"link", "/Users/link"}}},
		{"a junction to a directory is a home", "real", []Home{{"link", "/Users/link"}}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			root := writeTree(t, []string{"Users", "real"}, nil)
			makeJunction(t, root+"/"+test.target, root+"/Users/link")
			report := find(t.Context(), nil, root, "", nil, nil, nil)
			var homes []Home
			for _, home := range report.Homes {
				homes = append(homes, Home{home.User, strings.TrimPrefix(home.Path, root)})
			}
			if !reflect.DeepEqual(homes, test.homes) || len(report.Skipped) != 0 {
				t.Errorf("Homes = %v, Skipped = %v, want %v and nothing skipped", homes,
					report.Skipped, test.homes)
			}
		})
	}
}

func TestFindDropsAFileSymlinkToADirectory(t *testing.T) {
	root := writeTree(t, []string{"Users", "real"}, nil)
	// A symlink made without the directory flag is a file to File.Exists,
	// whatever it leads to, so it is dropped as a file.
	link := filepath.Join(syspath.ToNative(root), "Users", "link")
	err := windows.CreateSymbolicLink(utf16Pointer(t, link),
		utf16Pointer(t, filepath.Join(syspath.ToNative(root), "real")),
		allowUnprivilegedCreate)
	if err != nil {
		t.Skipf("cannot create a symbolic link here: %v", err)
	}
	if report := find(t.Context(), nil, root, "", nil, nil, nil); len(report.Homes) != 0 || len(report.Skipped) != 0 {
		t.Errorf("Homes = %v, Skipped = %v, want neither", report.Homes, report.Skipped)
	}
}

func TestParentListsReadsADriveRoot(t *testing.T) {
	system := syspath.SystemBase("") + "/Windows"
	if !parentLists(nil, system) {
		t.Errorf("parentLists(%q) = false, want true", system)
	}
	if parentLists(nil, syspath.SystemBase("")+"/no-such-directory-here") {
		t.Error("parentLists of an absent name = true, want false")
	}
}

// denyAccess denies the current user the rights denied on dir and restores
// the directory's access when the test ends so the temporary directory can
// go.
func denyAccess(t *testing.T, dir string, denied windows.ACCESS_MASK) {
	t.Helper()
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Skipf("cannot read the process token: %v", err)
	}
	entries := []windows.EXPLICIT_ACCESS{{
		AccessPermissions: denied,
		AccessMode:        windows.DENY_ACCESS,
		Inheritance:       windows.NO_INHERITANCE,
		Trustee: windows.TRUSTEE{
			TrusteeForm:  windows.TRUSTEE_IS_SID,
			TrusteeType:  windows.TRUSTEE_IS_USER,
			TrusteeValue: windows.TrusteeValueFromSID(user.User.Sid),
		},
	}}
	acl, err := windows.ACLFromEntries(entries, nil)
	if err != nil {
		t.Skipf("cannot build an access control list: %v", err)
	}
	err = windows.SetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION, nil, nil, acl, nil)
	if err != nil {
		t.Skipf("cannot set an access control list here: %v", err)
	}
	t.Cleanup(func() {
		_ = windows.SetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION, nil, nil, nil, nil)
	})
}

func TestFindKeepsAHomeWhoseListingIsDenied(t *testing.T) {
	cases := []struct {
		name   string
		denied windows.ACCESS_MASK
	}{
		{"a home that cannot be listed is still a home", windows.FILE_LIST_DIRECTORY},
		// NTFS lets whoever may list a directory read its entries'
		// attributes, so even a deny on reading them leaves the entry a
		// home, never a skipped candidate: what skippedHome relies on.
		{"a home whose own attributes are denied is still a home",
			windows.FILE_LIST_DIRECTORY | windows.FILE_READ_ATTRIBUTES | windows.FILE_TRAVERSE},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			root := writeTree(t, []string{"Users/locked"}, nil)
			locked := filepath.Join(syspath.ToNative(root), "Users", "locked")
			denyAccess(t, locked, test.denied)
			if _, err := os.ReadDir(locked); err == nil {
				t.Skip("the access control entry did not stop the listing")
			}
			report := find(t.Context(), nil, root, "", nil, nil, nil)
			want := []Home{{"locked", root + "/Users/locked"}}
			if !reflect.DeepEqual(report.Homes, want) || len(report.Skipped) != 0 {
				t.Errorf("Homes = %v, Skipped = %v, want %v and no skipped entries", report.Homes,
					report.Skipped, want)
			}
		})
	}
}

func TestRegistryProfilesAreCanonical(t *testing.T) {
	profiles := registryProfiles{}.Profiles()
	if len(profiles) == 0 {
		t.Fatal("ProfileList gave no profiles; every Windows machine has the system account's")
	}
	for _, profile := range profiles {
		if strings.Contains(profile.Path, `\`) || strings.HasSuffix(profile.Path, "/") ||
			profile.User != leaf(profile.Path) || !strings.HasPrefix(profile.SecurityID, "S-1-") {
			t.Errorf("profile %+v is not canonical", profile)
		}
	}
}

func TestCanonicalProfilePath(t *testing.T) {
	cases := map[string]string{
		`C:\Users\alice`:    "C:/Users/alice",
		`C:\Users\alice\\`:  "C:/Users/alice",
		`\\?\C:\Users\bob\`: "C:/Users/bob",
		`D:\`:               "D:",
	}
	for input, want := range cases {
		t.Run(input, func(t *testing.T) {
			if got := canonicalProfilePath(input); got != want {
				t.Errorf("canonicalProfilePath(%q) = %q, want %q", input, got, want)
			}
		})
	}
}

func TestFindReportsTheUsersFoundAndTheUnmatchedNames(t *testing.T) {
	cases := []struct {
		name, filter     string
		homes, unmatched []string
	}{
		{"an accented name in another case selects its home", "\u00c9MILE", []string{"\u00e9mile"}, nil},
		{"an ASCII name in another case selects its home", "ALICE", []string{"alice"}, nil},
		{"a name matching nothing selects nothing and is reported", "nobody,ALICE",
			[]string{"alice"}, []string{"nobody"}},
		{"no list reports nothing unmatched", "", []string{"alice", "\u00e9mile"}, nil},
		{"a skipped profile is no home for -u", "Public", nil, []string{"Public"}},
		{"a file candidate is no home for -u", "afile", nil, []string{"afile"}},
		{"a repeat in another case is reported once", "nobody,NOBODY", nil, []string{"nobody"}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			root := writeTree(t, []string{"Users/alice", "Users/\u00e9mile", "Users/Public"},
				[]string{"Users/afile"})
			report := find(t.Context(), nil, root, test.filter, nil, nil, nil)
			var homes []string
			for _, home := range report.Homes {
				homes = append(homes, home.User)
			}
			wantFound := []string{"alice", "\u00e9mile"}
			if !reflect.DeepEqual(homes, test.homes) || !reflect.DeepEqual(report.Unmatched, test.unmatched) ||
				!reflect.DeepEqual(report.Found, wantFound) {
				t.Errorf("homes %q, unmatched %q, found %q; want %q, %q, %q", homes, report.Unmatched,
					report.Found, test.homes, test.unmatched, wantFound)
			}
		})
	}
}

// TestAnImagePasswdHomeTakesTheDiskSpelling writes passwd homes in another
// case than the disk and with a backslash: the first is respelled and is one
// home with the home parent's match, the second names no candidate.
func TestAnImagePasswdHomeTakesTheDiskSpelling(t *testing.T) {
	root := writeTree(t, []string{"etc", "home/alice", "srv/bob"}, nil)
	passwd := "Alice:x:1:1::/HOME/ALICE:/bin/sh\nbob:x:2:2::/srv\\bob:/bin/sh\n"
	if err := os.WriteFile(syspath.ToNative(root+"/etc/passwd"), []byte(passwd), 0o644); err != nil {
		t.Fatal(err)
	}
	report := find(t.Context(), nil, root, "", nil, nil, nil)
	want := []Home{{"Alice", root + "/home/alice"}}
	if !reflect.DeepEqual(report.Homes, want) || len(report.Merged) != 0 ||
		!reflect.DeepEqual(report.Found, []string{"Alice", "alice"}) {
		t.Errorf("homes %v, merged %v, found %q; want %v, no merge, Alice and alice", report.Homes,
			report.Merged, report.Found, want)
	}
}

// TestAMissingImagePasswdHomeIsDropped has passwd homes that do not exist,
// one of them below a regular file and one holding a character no Windows
// name may hold: an image run drops them without a Skipped entry or a found
// user, as it does on Unix.
func TestAMissingImagePasswdHomeIsDropped(t *testing.T) {
	root := writeTree(t, []string{"etc"}, nil)
	passwd := "jdoe:x:1:1::/staff/j.doe:/bin/sh\nsub:x:2:2::/etc/passwd/sub:/bin/sh\n" +
		"odd:x:3:3::/srv/a?b:/bin/sh\n"
	if err := os.WriteFile(syspath.ToNative(root+"/etc/passwd"), []byte(passwd), 0o644); err != nil {
		t.Fatal(err)
	}
	report := find(t.Context(), nil, root, "", nil, nil, nil)
	if len(report.Skipped) != 0 || len(report.Found) != 0 || len(report.Homes) != 0 {
		t.Errorf("skipped %+v, found %q, homes %v; want none", report.Skipped, report.Found,
			report.Homes)
	}
}

func TestDropReachedRoots(t *testing.T) {
	cases := []struct {
		name          string
		root          string
		written, path string
		kept          bool
		distinct      bool
	}{
		{"a home reaching the image root", "C:/img", "C:/img/Users/x/../..", "C:/img", false, false},
		{"a home reaching the image root in another case", "C:/img", "C:/img/x/..", "c:/IMG",
			false, false},
		{"a home reaching a directory differing from the root only in case", "C:/img",
			"C:/x/../IMG", "C:/IMG", true, true},
		{"a home reaching a drive root on a live run", "", "D:/x/..", "D:", false, false},
		{"a home written as the image root, not reached", "C:/img", "C:/img", "C:/img", true, false},
		{"a home reaching a UNC image root", "//srv/share", "//srv/share/x/..", "//srv/share",
			false, false},
		{"a home reaching a share root on a live run", "", "//srv/share/x/..", "//srv/share",
			true, false},
		{"a home reaching a directory under the root", "C:/img", "C:/img/Users/x/../a",
			"C:/img/Users/a", true, false},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			// The file system's answer for two spellings of one path.
			same := func(string, string) bool { return !test.distinct }
			homes, written := dropReachedRoots([]Home{{"u", test.path}}, []string{test.written},
				test.root, same)
			if kept := len(homes) == 1 && len(written) == 1; kept != test.kept {
				t.Errorf("dropReachedRoots kept %v (%v), want %v", homes, written, test.kept)
			}
		})
	}
}

func TestFindMergesOnlyHomesReachingWrittenApart(t *testing.T) {
	root := writeTree(t, []string{"Users/alice", "Users/bob"}, nil)
	alice := root + "/Users/alice"
	// bob's home, once reached, is alice's: as a dotted home reaching it.
	reach := func(path string) string {
		if syspath.Equal(path, root+"/Users/bob") {
			return alice
		}
		return path
	}
	report := find(t.Context(), nil, root, "", nil, nil, reach)
	want := []Merge{{Path: alice, Kept: "alice", Dropped: "bob"}}
	if !reflect.DeepEqual(report.Merged, want) || len(report.Homes) != 1 {
		t.Errorf("Merged %+v, homes %+v; want %+v and alice's home alone", report.Merged,
			report.Homes, want)
	}
	// Two candidates written apart only in ASCII case are one path as
	// written: kept once, silently.
	homes, _, _, merged := filterProfiles([]Home{{"alice", alice}, {"ALICE", alice}},
		[]string{alice, strings.ToUpper(alice)}, "", nil, imageRule(root), false, nil)
	if len(merged) != 0 || len(homes) != 1 {
		t.Errorf("a case-only repeat: homes %+v, merged %+v; want one home, no merge", homes,
			merged)
	}
	// Written apart by dots, reaching one directory: reported.
	_, _, _, merged = filterProfiles([]Home{{"alice", alice}, {"dot", alice}},
		[]string{alice, root + "/Users/x/../alice"}, "", nil, imageRule(root), false, nil)
	if want := []Merge{{Path: alice, Kept: "alice", Dropped: "dot"}}; !reflect.DeepEqual(merged,
		want) {
		t.Errorf("a dotted repeat: merged %+v, want %+v", merged, want)
	}
}
