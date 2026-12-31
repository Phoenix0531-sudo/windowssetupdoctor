package doctor

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestPythonVersionPin(t *testing.T) {
	for _, tc := range []struct {
		pin, version, want string
	}{
		{"3.12", "3.12.10150.1013", ""},
		{"3.12.10", "3.12.10150.1013", ""},
		{"3.12.0", "3.12.150.1013", ""},
		{"3.8", "3.12.10150.1013", "warning"},
		{"3.12.1", "3.12.10150.1013", "warning"},
		{"3.12", "", "info"},
		{"3.12.1", "3.12.1141.1013", "info"},
		{"3.12.1", "3.12.1.0", "info"},
		{"system", "3.12.10150.1013", "info"},
		{"3.11\n3.12", "3.12.10150.1013", "info"},
	} {
		t.Run(tc.pin+"/"+tc.version, func(t *testing.T) {
			dir := t.TempDir()
			makeFile(t, dir, ".python-version", tc.pin+"\r\n")
			makeFile(t, dir, "python.exe", "fixture")
			s := mockWindows()
			s.ver = func(string) (string, string) { return tc.version, "windows-file-version" }
			r, err := s.scan(Options{Workspace: dir, Path: dir})
			if err != nil {
				t.Fatal(err)
			}
			if tc.want == "" {
				if len(r.Findings) != 0 {
					t.Fatalf("unexpected findings: %+v", r.Findings)
				}
				return
			}
			if len(r.Findings) != 1 || r.Findings[0].Severity != tc.want {
				t.Fatalf("expected one %s, got %+v", tc.want, r.Findings)
			}
			f := r.Findings[0]
			if tc.want == "warning" && (f.Code != "PYTHON_PIN_MISMATCH" ||
				!strings.Contains(f.Detail, tc.pin) || !strings.Contains(f.Detail, "3.12.10")) {
				t.Errorf("missing versions: %+v", f)
			}
			if r.Redacted().Findings[0].Detail != "[redacted]" {
				t.Error("version detail was not redacted")
			}
		})
	}
}

func TestPythonShims(t *testing.T) {
	for _, tc := range []struct {
		exts    string
		withExe bool
		want    string
	}{
		{".EXE;.BAT;.CMD", false, "python.bat"},
		{".cmd;.BAT;.exe", true, "python.cmd"},
		{".EXE;.BAT;.CMD", true, "python.exe"},
		{"", false, "python.bat"},
		{".CMD;.BAT", false, "python.cmd"},
	} {
		t.Run(tc.exts+"/"+tc.want, func(t *testing.T) {
			root := t.TempDir()
			shims := filepath.Join(root, "shims")
			bin := filepath.Join(root, "bin")
			makeFile(t, shims, "python.bat", "fixture")
			makeFile(t, shims, "python.cmd", "fixture")
			if tc.withExe {
				makeFile(t, shims, "python.exe", "fixture")
			}
			real := makeFile(t, bin, "python.exe", "fixture")
			s := mockWindows()
			s.ver = func(p string) (string, string) {
				if filepath.Ext(p) != ".exe" {
					t.Fatalf("tried to look up a version for a shim: %s", p)
				}
				return "3.12.10150.1013", "windows-file-version"
			}
			r, err := s.scan(Options{Workspace: root, Path: shims + ";" + bin, PathExt: tc.exts})
			if err != nil {
				t.Fatal(err)
			}
			py := r.Tools[0]
			if py.Path != filepath.Join(shims, tc.want) {
				t.Fatalf("wrong selection: %+v", py)
			}
			shim := tc.want != "python.exe"
			if (py.Evidence == "shim") != shim || (py.Version == "") != shim || hasCode(r, "PYTHON_SHIM") != shim {
				t.Fatalf("wrong evidence: %+v, findings: %+v", py, r.Findings)
			}
			if strings.Contains(tc.exts, ".EXE") && (len(py.Candidates) != 2 || py.Candidates[1] != real) {
				t.Fatalf("lost the later executable: %+v", py.Candidates)
			}
		})
	}
}
