//go:build windows

package safeio

// Windows read layer (feature 015, research R2–R4). Standard library syscall
// only: no golang.org/x/sys/windows and no DLL loading by name.
//
//   - Identity: volume serial number and 64-bit file index from
//     GetFileInformationByHandle on a handle opened without following a
//     reparse point. FileInfo.Sys() on Windows carries neither.
//   - Links: any entry with FILE_ATTRIBUTE_REPARSE_POINT (symbolic links,
//     junctions, mount points and other reparse points) is refused. Go
//     reports junctions as ModeIrregular, not ModeSymlink.
//   - Races: Windows has no openat/O_NOFOLLOW per component and no
//     /proc/self/fd. Instead every directory from the root to the target's
//     parent is opened in turn, checked, and held open, with data access and
//     a share mode without FILE_SHARE_DELETE, until the read finishes. While
//     those handles are open no component can be renamed, deleted or
//     replaced, so the path read is the path checked.

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

const (
	fileReadAttributes    = 0x00000080 // FILE_READ_ATTRIBUTES; not in package syscall
	errorSharingViolation = syscall.Errno(32)
	noFollowFlags         = syscall.FILE_FLAG_OPEN_REPARSE_POINT | syscall.FILE_FLAG_BACKUP_SEMANTICS
)

// winInfo is a FileInfo with the handle-based identity attached.
type winInfo struct {
	os.FileInfo
	vol   uint32
	idx   uint64
	attrs uint32
}

func deviceOf(fi os.FileInfo) (uint64, bool) {
	if w, ok := fi.(*winInfo); ok {
		return uint64(w.vol), true
	}
	return 0, false
}

// fileID identifies a file by volume serial number and file index. Two
// paths to one file (a hard link, or another letter case) give the same ID.
func fileID(fi os.FileInfo) string {
	w, ok := fi.(*winInfo)
	if !ok {
		return ""
	}
	return strconv.FormatUint(uint64(w.vol), 10) + ":" + strconv.FormatUint(w.idx>>32, 10) + ":" + strconv.FormatUint(w.idx&0xffffffff, 10)
}

// isLink reports any reparse point, and anything Go itself marks as a link
// or an irregular entry.
func isLink(fi os.FileInfo) bool {
	if fi.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
		return true
	}
	switch s := fi.(type) {
	case *winInfo:
		return s.attrs&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0
	}
	if d, ok := fi.Sys().(*syscall.Win32FileAttributeData); ok && d != nil {
		return d.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0
	}
	return false
}

// openHandle opens path without following a final reparse point. share
// never includes FILE_SHARE_DELETE for handles that are held (see the file
// comment); a short-lived metadata handle passes all three share flags.
func openHandle(path string, access, share uint32) (syscall.Handle, *syscall.ByHandleFileInformation, error) {
	p, err := syscall.UTF16PtrFromString(longPath(path))
	if err != nil {
		return syscall.InvalidHandle, nil, errCode(CodeUnsafe)
	}
	h, err := syscall.CreateFile(p, access, share, nil, syscall.OPEN_EXISTING, noFollowFlags, 0)
	if err != nil {
		return syscall.InvalidHandle, nil, mapWinErr(err)
	}
	var info syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(h, &info); err != nil {
		syscall.CloseHandle(h)
		return syscall.InvalidHandle, nil, errCode(CodeUnavailable)
	}
	return h, &info, nil
}

// longPath adds the \\?\ prefix to an absolute drive path so paths longer
// than MAX_PATH are opened as given, never truncated. UNC and already
// prefixed paths are left alone.
func longPath(path string) string {
	if len(path) >= 3 && path[1] == ':' && (path[2] == '\\' || path[2] == '/') {
		return `\\?\` + strings.ReplaceAll(path, "/", `\`)
	}
	return path
}

func mapWinErr(err error) error {
	switch err {
	case syscall.ERROR_FILE_NOT_FOUND, syscall.ERROR_PATH_NOT_FOUND:
		return errCode(CodeNotFound)
	case errorSharingViolation, syscall.ERROR_ACCESS_DENIED:
		return errCode(CodeUnavailable)
	}
	return errCode(CodeUnavailable)
}

func identityOf(path string) (*syscall.ByHandleFileInformation, error) {
	h, info, err := openHandle(path, fileReadAttributes, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE)
	if err != nil {
		return nil, err
	}
	syscall.CloseHandle(h)
	return info, nil
}

func wrap(fi os.FileInfo, info *syscall.ByHandleFileInformation) *winInfo {
	return &winInfo{
		FileInfo: fi,
		vol:      info.VolumeSerialNumber,
		idx:      uint64(info.FileIndexHigh)<<32 | uint64(info.FileIndexLow),
		attrs:    info.FileAttributes,
	}
}

// withIdentity attaches the identity of path to fi.
func withIdentity(fi os.FileInfo, path string) (os.FileInfo, error) {
	info, err := identityOf(path)
	if err != nil {
		return nil, err
	}
	return wrap(fi, info), nil
}

// lstat is os.Lstat plus the handle-based identity. A missing path keeps
// os.Lstat's not-exist error so callers can test os.IsNotExist.
func lstat(path string) (os.FileInfo, error) {
	fi, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	return withIdentity(fi, path)
}

func fstat(f *os.File) (os.FileInfo, error) {
	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}
	var info syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(syscall.Handle(f.Fd()), &info); err != nil {
		return nil, err
	}
	return wrap(fi, &info), nil
}

func closeChain(chain []syscall.Handle) {
	for i := len(chain) - 1; i >= 0; i-- {
		syscall.CloseHandle(chain[i])
	}
}

// openChain opens and holds root and every directory between root and dir
// (inclusive). Each must be a directory, not a reparse point, on the
// root's volume. It returns the held handles and the root's volume serial.
func openChain(root, dir string) ([]syscall.Handle, uint32, error) {
	rel, err := filepath.Rel(root, dir)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return nil, 0, errCode(CodeUnsafe)
	}
	paths := []string{root}
	if rel != "." {
		cur := root
		for _, part := range strings.Split(rel, string(filepath.Separator)) {
			cur = filepath.Join(cur, part)
			paths = append(paths, cur)
		}
	}
	var chain []syscall.Handle
	var vol uint32
	for i, p := range paths {
		h, info, err := openHandle(p, syscall.FILE_LIST_DIRECTORY|fileReadAttributes, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE)
		if err != nil {
			closeChain(chain)
			return nil, 0, err
		}
		chain = append(chain, h)
		if i == 0 {
			vol = info.VolumeSerialNumber
		}
		if info.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0 ||
			info.FileAttributes&syscall.FILE_ATTRIBUTE_DIRECTORY == 0 ||
			info.VolumeSerialNumber != vol {
			closeChain(chain)
			return nil, 0, errCode(CodeUnsafe)
		}
	}
	return chain, vol, nil
}

// openTarget holds the chain to path's parent, then opens path itself.
func openTarget(root, path string, access uint32, wantDir bool) (*os.File, func(), error) {
	chain, vol, err := openChain(root, filepath.Dir(path))
	if err != nil {
		return nil, noRelease, err
	}
	release := func() { closeChain(chain) }
	h, info, err := openHandle(path, access, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE)
	if err != nil {
		release()
		return nil, noRelease, err
	}
	isDir := info.FileAttributes&syscall.FILE_ATTRIBUTE_DIRECTORY != 0
	bad := info.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0 || isDir != wantDir || info.VolumeSerialNumber != vol
	if !bad && !wantDir {
		if t, err := syscall.GetFileType(h); err != nil || t != syscall.FILE_TYPE_DISK {
			bad = true
		}
	}
	if bad {
		syscall.CloseHandle(h)
		release()
		return nil, noRelease, errCode(CodeUnsafe)
	}
	return os.NewFile(uintptr(h), path), release, nil
}

func noRelease() {}

// openNoFollow opens a regular file for reading while holding its parent
// chain. Call the release function after closing the file.
func openNoFollow(root, path string) (*os.File, func(), error) {
	return openTarget(root, path, syscall.GENERIC_READ, false)
}

// openDirNoFollow opens a directory for listing while holding its parent chain.
func openDirNoFollow(root, path string) (*os.File, func(), error) {
	return openTarget(root, path, syscall.FILE_LIST_DIRECTORY|fileReadAttributes, true)
}

// confirmOpened re-checks the open handle. The held chain already prevents
// a component from being swapped, so no path re-resolution is needed.
func confirmOpened(f *os.File, _ string) error {
	var info syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(syscall.Handle(f.Fd()), &info); err != nil {
		return errCode(CodeUnavailable)
	}
	if info.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		return errCode(CodeUnsafe)
	}
	return nil
}
