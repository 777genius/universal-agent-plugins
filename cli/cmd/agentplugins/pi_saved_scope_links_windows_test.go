package main

import (
	"os"
	"runtime"

	"golang.org/x/sys/windows"
)

func piSavedSingleLink(file *os.File, _ os.FileInfo) bool {
	defer runtime.KeepAlive(file)
	var info windows.ByHandleFileInformation
	return windows.GetFileInformationByHandle(windows.Handle(file.Fd()), &info) == nil && info.NumberOfLinks == 1
}
