//go:build windows

package recentfiles

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

func loadRecentFiles() []recentFile {
	appData, err := os.UserConfigDir()
	if err != nil {
		return nil
	}
	entries, err := os.ReadDir(filepath.Join(appData, "Microsoft", "Windows", "Recent"))
	if err != nil {
		return nil
	}
	sort.SliceStable(entries, func(i, j int) bool {
		left, leftErr := entries[i].Info()
		right, rightErr := entries[j].Info()
		if leftErr != nil || rightErr != nil {
			return false
		}
		return left.ModTime().After(right.ModTime())
	})
	files := make([]recentFile, 0, recentFileLoadLimit)
	seen := make(map[string]struct{}, recentFileLoadLimit)
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".lnk") {
			continue
		}
		shortcut := filepath.Join(appData, "Microsoft", "Windows", "Recent", entry.Name())
		path := windowsShortcutTarget(shortcut)
		if path == "" {
			continue
		}
		info, err := os.Stat(path)
		if err != nil || info.IsDir() {
			continue
		}
		if _, ok := seen[path]; ok {
			continue
		}
		seen[path] = struct{}{}
		files = append(files, recentFile{Path: path, Name: filepath.Base(path)})
		if len(files) == recentFileLoadLimit {
			break
		}
	}
	return files
}

func windowsShortcutTarget(path string) string {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	coInitialize := windows.NewLazySystemDLL("ole32.dll").NewProc("CoInitializeEx")
	coUninitialize := windows.NewLazySystemDLL("ole32.dll").NewProc("CoUninitialize")
	coCreateInstance := windows.NewLazySystemDLL("ole32.dll").NewProc("CoCreateInstance")
	result, _, _ := coInitialize.Call(0, 2)
	if int32(result) < 0 {
		return ""
	}
	defer coUninitialize.Call()

	clsidShellLink := windows.GUID{Data1: 0x00021401, Data4: [8]byte{0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	iidShellLink := windows.GUID{Data1: 0x000214f9, Data4: [8]byte{0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	iidPersistFile := windows.GUID{Data1: 0x0000010b, Data4: [8]byte{0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	var shellLink uintptr
	result, _, _ = coCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsidShellLink)),
		0,
		1,
		uintptr(unsafe.Pointer(&iidShellLink)),
		uintptr(unsafe.Pointer(&shellLink)),
	)
	if int32(result) < 0 || shellLink == 0 {
		return ""
	}
	defer comRelease(shellLink)

	var persistFile uintptr
	if comQueryInterface(shellLink, &iidPersistFile, &persistFile) < 0 || persistFile == 0 {
		return ""
	}
	defer comRelease(persistFile)

	shortcutPath, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return ""
	}
	if comCall(persistFile, 5, uintptr(unsafe.Pointer(shortcutPath)), 0x40) < 0 {
		return ""
	}

	var target [32768]uint16
	if comCall(shellLink, 3, uintptr(unsafe.Pointer(&target[0])), uintptr(len(target)), 0, 0) < 0 {
		return ""
	}
	return strings.TrimSpace(windows.UTF16ToString(target[:]))
}

func comQueryInterface(object uintptr, iid *windows.GUID, result *uintptr) int32 {
	return comCall(object, 0, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(result)))
}

func comRelease(object uintptr) {
	comCall(object, 2)
}

func comCall(object uintptr, index int, args ...uintptr) int32 {
	vtable := *(*uintptr)(unsafe.Pointer(object))
	method := *(*uintptr)(unsafe.Add(unsafe.Pointer(vtable), uintptr(index)*unsafe.Sizeof(uintptr(0))))
	parameters := make([]uintptr, 0, len(args)+1)
	parameters = append(parameters, object)
	parameters = append(parameters, args...)
	result, _, _ := syscall.SyscallN(method, parameters...)
	return int32(result)
}
