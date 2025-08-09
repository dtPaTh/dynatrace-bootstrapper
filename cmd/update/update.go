package update

import (
	"path/filepath"
	"github.com/Dynatrace/dynatrace-bootstrapper/pkg/utils/fs/symlink"
	"github.com/go-logr/logr"
	"github.com/spf13/afero"
)

var (
	origTo string
	versionedTo string
)

const (
	InstallerVersionFilePath = "agent/installer.version"
	currentDirectoryName     = "current"
)

func GetVersion(log logr.Logger, fs afero.Afero, targetDir string) (string, error) {

	versionFilePath := filepath.Join(targetDir, InstallerVersionFilePath)

	version, err := fs.ReadFile(versionFilePath)
	if err != nil {
		log.Info("failed to get the version", "version-file", versionFilePath)

		return "", err
	}

	return string(version), nil
}

func CheckUpdate(log logr.Logger, fs afero.Afero, from, to string) (bool, error) {
	
	origTo = to

	log.Info("Check if updating is necessary...")
	newVersion, err := GetVersion(log, fs, from)
	if (err != nil){
		return false, err
	}
	log.Info("New version: "+ newVersion)
	versionedTo = filepath.Join(to, newVersion)

	if fileInfo, _ := fs.Stat(versionedTo); fileInfo != nil {
		log.Info("Version directory already exists. Skip updating!")
		return false, nil
	}
	return true, nil;
}

func GetVersionTargetDirectory() string {
	return versionedTo
}

func CreateCurrentVersionSymlink(log logr.Logger, fs afero.Afero) error {

	symlinkDir := filepath.Join(origTo, currentDirectoryName)
	log.Info("Create/update symlink for the new agent version: "+symlinkDir+" -> "+versionedTo)

	if fileInfo, _ := fs.Stat(symlinkDir); fileInfo != nil {
		log.Info("Remove existing symlink: "+symlinkDir)
		err := fs.Remove(symlinkDir)
		if err != nil  {
			return err
		}
	}

	return symlink.Create(log, fs.Fs, versionedTo, symlinkDir)
}

