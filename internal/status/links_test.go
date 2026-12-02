package status

import (
	"os"
	"runtime"
	"testing"
)

// symlinkOrSkip creates a symbolic link. Windows may refuse to create one
// without Developer Mode or administrator rights; the test then skips with
// the reason, and junction refusal is covered by the Windows-only tests
// (feature 015, research R5).
func symlinkOrSkip(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		if runtime.GOOS == "windows" {
			t.Skip("symlink creation not permitted on this Windows machine: " + err.Error())
		}
		t.Fatal(err)
	}
}

// mkfifoOrSkip creates a named pipe. Windows has no FIFO files: the test
// skips with the reason (refusal of non-regular entries on Windows is covered
// by the reparse-point tests).
func mkfifoOrSkip(t *testing.T, path string) {
	t.Helper()
	if err := mkfifo(path); err != nil {
		if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
			t.Skip("named pipes are not files on " + runtime.GOOS + ": " + err.Error())
		}
		t.Fatal(err)
	}
}
