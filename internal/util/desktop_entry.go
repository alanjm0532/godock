package util

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/alanjm0532/godock/internal/constants"
)

// PrepareDesktopEntryEnvironment lets desktop portals identify the app when
// an autostart entry launches the executable directly.
func PrepareDesktopEntryEnvironment() {
	if !IsLinux() || os.Getenv("GIO_LAUNCHED_DESKTOP_FILE") != "" {
		return
	}
	executable, err := os.Executable()
	if err != nil {
		return
	}
	base := strings.TrimSuffix(filepath.Base(executable), filepath.Ext(executable))
	for _, name := range []string{base + ".desktop", constants.AppIdentifier + ".desktop"} {
		for _, directory := range desktopApplicationDirectories() {
			path := filepath.Join(directory, name)
			info, statErr := os.Stat(path)
			if statErr == nil && info.Mode().IsRegular() {
				_ = os.Setenv("GIO_LAUNCHED_DESKTOP_FILE", path)
				return
			}
		}
	}
}

func desktopApplicationDirectories() []string {
	directories := make([]string, 0, 3)
	if dataHome := os.Getenv("XDG_DATA_HOME"); dataHome != "" {
		directories = append(directories, filepath.Join(dataHome, "applications"))
	} else if home, err := os.UserHomeDir(); err == nil {
		directories = append(directories, filepath.Join(home, ".local", "share", "applications"))
	}
	dataDirs := os.Getenv("XDG_DATA_DIRS")
	if dataDirs == "" {
		dataDirs = "/usr/local/share:/usr/share"
	}
	for directory := range strings.SplitSeq(dataDirs, string(os.PathListSeparator)) {
		if directory != "" {
			directories = append(directories, filepath.Join(directory, "applications"))
		}
	}
	return directories
}
