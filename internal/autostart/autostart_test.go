package autostart

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows/registry"
)

// testKeys returns keys below HKCU\Software\Nook Test, deleted after the test.
func testKeys(t *testing.T) keys {
	t.Helper()
	const base = `Software\Nook Test`
	k := keys{run: base + `\Run`, approved: base + `\Approved`}
	clean := func() {
		for _, path := range []string{k.run, k.approved, base} {
			_ = registry.DeleteKey(registry.CURRENT_USER, path)
		}
	}
	clean()
	t.Cleanup(clean)
	return k
}

func setApproved(t *testing.T, k keys, data []byte) {
	t.Helper()
	key, _, err := registry.CreateKey(registry.CURRENT_USER, k.approved, registry.SET_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = key.Close() }()
	if err := key.SetBinaryValue(valueName, data); err != nil {
		t.Fatal(err)
	}
}

func TestEnableAndDisable(t *testing.T) {
	k := testKeys(t)
	const exe = `C:\Program Files\Nook folder\nook.exe`
	if k.on() {
		t.Error("on without an entry")
	}
	if err := k.disable(); err != nil {
		t.Errorf("disable without an entry: %v", err)
	}
	if err := k.enable(exe); err != nil {
		t.Fatal(err)
	}
	if got, ok := k.target(); got != exe || !ok || !k.on() {
		t.Errorf("entry for %q, %v, on %v", got, ok, k.on())
	}
	// turned off in the task manager, then on again in nook.
	setApproved(t, k, []byte{3, 0, 0, 0, 1, 2, 3, 4, 5, 6, 7, 8})
	if _, ok := k.target(); !ok || k.on() {
		t.Errorf("entry %v, on %v after the task manager turned it off", ok, k.on())
	}
	if err := k.enable(exe); err != nil {
		t.Fatal(err)
	}
	if !k.on() {
		t.Error("still off")
	}
	if err := k.disable(); err != nil {
		t.Fatal(err)
	}
	if _, ok := k.target(); ok || k.on() {
		t.Error("the entry is still there")
	}
}

func TestTurnedOff(t *testing.T) {
	k := testKeys(t)
	for _, tt := range []struct {
		data []byte
		want bool
	}{
		{[]byte{2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, false},
		{[]byte{3, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, true},
		{[]byte{6, 0, 0, 0}, false},
		{[]byte{7, 0, 0, 0}, true},
		{[]byte{}, false},
	} {
		setApproved(t, k, tt.data)
		if got := k.turnedOff(); got != tt.want {
			t.Errorf("% X: turned off %v, want %v", tt.data, got, tt.want)
		}
	}
}

func TestRepair(t *testing.T) {
	const exe = `C:\new place\nook.exe`
	there := filepath.Join(t.TempDir(), "other nook.exe")
	if err := os.WriteFile(there, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	gone := filepath.Join(t.TempDir(), "gone", "nook.exe")
	tests := []struct {
		name, old, want string
	}{
		{"no entry", "", ""},
		{"file still there", there, there},
		{"file gone", gone, exe},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			k := testKeys(t)
			if tt.old != "" {
				if err := k.write(tt.old); err != nil {
					t.Fatal(err)
				}
			}
			// what the task manager says stays.
			setApproved(t, k, []byte{3})
			if err := k.repair(exe); err != nil {
				t.Fatal(err)
			}
			if got, ok := k.target(); got != tt.want || ok != (tt.want != "") {
				t.Errorf("entry for %q, %v, want %q", got, ok, tt.want)
			}
			if !k.turnedOff() {
				t.Error("repair turned it on")
			}
		})
	}
}

func TestProgram(t *testing.T) {
	for cmd, want := range map[string]string{
		`"C:\a b\nook.exe"`:    `C:\a b\nook.exe`,
		`"C:\a b\nook.exe" -x`: `C:\a b\nook.exe`,
		`C:\a b\nook.exe`:      `C:\a b\nook.exe`,
		`"C:\cut off\nook.exe`: `C:\cut off\nook.exe`,
		"":                     "",
	} {
		if got := program(cmd); got != want {
			t.Errorf("%s: %q, want %q", cmd, got, want)
		}
	}
}
