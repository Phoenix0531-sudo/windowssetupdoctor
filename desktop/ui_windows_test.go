package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"unsafe"
)

func TestFolderFromPIDL(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := coInitialize.Call(0, 2)
	if uint32(hr) > 1 {
		t.Fatalf("CoInitializeEx failed: %#x", uint32(hr))
	}
	defer coUninitialize.Call()

	base := t.TempDir()
	long := filepath.Join(base, strings.Repeat("subfolder ", 14)+"a", strings.Repeat("subfolder ", 14)+"b")
	if err := os.MkdirAll(long, 0o700); err != nil {
		t.Fatal(err)
	}
	parse := shell.NewProc("SHParseDisplayName")
	for _, want := range []string{base, long} {
		// Get the same kind of absolute item ID list as the picker without opening a window.
		var pidl uintptr
		name := wide(want)
		hr, _, _ := parse.Call(uintptr(unsafe.Pointer(name)), 0, uintptr(unsafe.Pointer(&pidl)), 0, 0)
		runtime.KeepAlive(name)
		if int32(hr) < 0 || pidl == 0 {
			t.Fatalf("SHParseDisplayName for %d characters failed: %#x", len(want), uint32(hr))
		}
		got, err := folderFromPIDL(pidl)
		coFree.Call(pidl)
		if err != nil {
			t.Fatalf("converting %d characters: %v", len(want), err)
		}
		// The shell can expand a short name in the temporary directory.
		selected, err := os.Stat(got)
		if err != nil {
			t.Fatal(err)
		}
		expected, err := os.Stat(want)
		if err != nil {
			t.Fatal(err)
		}
		if !os.SameFile(selected, expected) {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
}

func TestPickerRejectsNetworkFolders(t *testing.T) {
	for _, path := range []string{`\\server\share\project`, `\\?\UNC\server\share\project`} {
		if localDrivePath(path) {
			t.Errorf("accepted %q as a local drive", path)
		}
	}
}
