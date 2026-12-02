//go:build !linux && !darwin && !windows

package safeio

import "os"

func deviceOf(os.FileInfo) (uint64, bool) { return 0, false }

func fileID(os.FileInfo) string { return "" }

func isLink(fi os.FileInfo) bool { return fi.Mode()&os.ModeSymlink != 0 }

func lstat(path string) (os.FileInfo, error) { return os.Lstat(path) }

func fstat(f *os.File) (os.FileInfo, error) { return f.Stat() }

func withIdentity(fi os.FileInfo, _ string) (os.FileInfo, error) { return fi, nil }

func noRelease() {}

func openNoFollow(_, _ string) (*os.File, func(), error) {
	return nil, noRelease, errCode(CodeUnsupported)
}

func confirmOpened(*os.File, string) error {
	return errCode(CodeUnsupported)
}

func openDirNoFollow(_, _ string) (*os.File, func(), error) {
	return nil, noRelease, errCode(CodeUnsupported)
}
