//go:build !windows
// +build !windows

package streamdeckplugin

import "os"

func NewProcessExitGroup() (ProcessExitGroup, error)             { return nil, nil }
func AttachProcessToJob(_ ProcessExitGroup, _ *os.Process) error { return nil }
