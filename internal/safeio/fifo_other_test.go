//go:build !linux && !darwin

package safeio

import "errors"

func mkfifo(string) error {
	return errors.New("named pipes cannot be created as files on this platform")
}
