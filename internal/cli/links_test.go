package cli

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
