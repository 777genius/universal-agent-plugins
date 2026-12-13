//go:build !windows

package main

import (
	"os"
	"syscall"
)

func piSavedSingleLink(_ *os.File, info os.FileInfo) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && stat.Nlink == 1
}
