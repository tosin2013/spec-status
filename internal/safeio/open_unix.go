//go:build linux || darwin

package safeio

import (
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"
)

func deviceOf(fi os.FileInfo) (uint64, bool) {
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok || st == nil {
		return 0, false
	}
	return uint64(st.Dev), true
}

// fileID identifies a file by device and inode.
func fileID(fi os.FileInfo) string {
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok || st == nil {
		return ""
	}
	return strconv.FormatUint(uint64(st.Dev), 10) + ":" + strconv.FormatUint(uint64(st.Ino), 10)
}

// isLink reports a symbolic link. Unix has no other link-like entry kind
// that a confined read must refuse.
func isLink(fi os.FileInfo) bool { return fi.Mode()&os.ModeSymlink != 0 }

// lstat, fstat and withIdentity are the platform's metadata calls. On Unix
// the device and inode are already in FileInfo.Sys(), so they add nothing.
func lstat(path string) (os.FileInfo, error) { return os.Lstat(path) }

func fstat(f *os.File) (os.FileInfo, error) { return f.Stat() }

func withIdentity(fi os.FileInfo, _ string) (os.FileInfo, error) { return fi, nil }

func noRelease() {}

// openNoFollow opens without following a final symlink. O_NONBLOCK keeps the
// open from waiting on a FIFO that replaced a regular file after the Lstat
// check; the caller's fstat then rejects anything that is not a regular file.
// Regular-file reads are unaffected by O_NONBLOCK. The release function is a
// no-op on Unix; on Windows it closes the held parent handles.
func openNoFollow(_, path string) (*os.File, func(), error) {
	fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, noRelease, mapOpenErr(err)
	}
	return os.NewFile(uintptr(fd), path), noRelease, nil
}

// openDirNoFollow opens a directory for listing without following a final symlink.
func openDirNoFollow(_, path string) (*os.File, func(), error) {
	fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_DIRECTORY|syscall.O_CLOEXEC, 0)
	if err != nil {
		if err == syscall.ENOTDIR {
			return nil, noRelease, errCode(CodeUnsafe)
		}
		return nil, noRelease, mapOpenErr(err)
	}
	return os.NewFile(uintptr(fd), path), noRelease, nil
}

func confirmOpened(f *os.File, root string) error {
	if runtime.GOOS != "linux" {
		// Darwin has no /proc/self/fd. Reads there rely on O_NOFOLLOW, the
		// symlink-component check, the device check, and the before/after
		// identity check. A parent directory swapped between those checks
		// and the open is a documented residual limit on Darwin.
		return nil
	}
	link, err := os.Readlink("/proc/self/fd/" + itoa(int(f.Fd())))
	if err != nil {
		return errCode(CodeUnsupported)
	}
	if strings.HasSuffix(link, " (deleted)") {
		return errCode(CodeChanged)
	}
	if !within(root, link) {
		return errCode(CodeUnsafe)
	}
	return nil
}

func mapOpenErr(err error) error {
	if err == nil {
		return nil
	}
	if os.IsNotExist(err) {
		return errCode(CodeNotFound)
	}
	if err == syscall.ELOOP {
		return errCode(CodeUnsafe)
	}
	return errCode(CodeUnavailable)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [32]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
