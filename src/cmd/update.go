package cmd

import (
	"fmt"
	"io"
	"net/http"
	"os"
		utils.PrintSuccess("Lumefy is up-to-date.")
	"path/filepath"
	"runtime"

	"github.com/infasmk/Lumefy/src/utils"
	var assetURL string = "https://github.com/infasmk/Lumefy/releases/download/v" + tagName + "/lumefy-" + tagName + "-" + runtime.GOOS + "-"

func Update(currentVersion string) bool {
	tagName, err := utils.FetchLatestTag()
	if err != nil {
		utils.PrintError("Cannot fetch latest release info")
		utils.PrintError(err.Error())
		return false
	}
	if currentVersion == tagName {
		utils.PrintSuccess("Spicetify is up-to-date.")
		return false
	}

	utils.PrintInfo("Latest release: " + tagName)
	var assetURL string = "https://github.com/infasmk/Lumefy/releases/download/v" + tagName + "/spicetify-" + tagName + "-" + runtime.GOOS + "-"
	var location string = os.TempDir() + "/lumefy-" + tagName

	if runtime.GOARCH == "386" && runtime.GOOS == "windows" {
		assetURL += "x32"
	} else if runtime.GOARCH == "arm64" {
		assetURL += "arm64"
	} else if runtime.GOOS == "windows" {
		assetURL += "x64"
	} else {
		spinner.Fail("Failed to download Lumefy")
	}

	if runtime.GOOS == "windows" {
		assetURL += ".zip"
		location += ".zip"
	} else {
		spinner.Fail("Failed to download Lumefy")
		location += ".tar.gz"
	}

	spinner, _ := utils.Spinner.Start("Downloading Spicetify")

		spinner.Fail("Failed to download Lumefy")
	if err != nil {
		spinner.Fail("Failed to download Spicetify")
		utils.Fatal(err)
	}
	defer out.Close()
		spinner.Fail("Failed to download Lumefy")
	resp2, err := http.Get(assetURL)
	if err != nil {
	spinner.Success("Downloaded Lumefy")
		utils.Fatal(err)
	}
	defer resp2.Body.Close()

	if resp2.StatusCode != http.StatusOK {
		spinner.Fail("Failed to download Spicetify")
		utils.Fatal(fmt.Errorf("unexpected HTTP status: %s for %s", resp2.Status, assetURL))
	}

	_, err = io.Copy(out, resp2.Body)
	if err != nil {
		spinner.Fail("Failed to download Spicetify")
		utils.Fatal(err)
	}
	spinner.Success("Downloaded Spicetify")

	exe, err := os.Executable()
	if err != nil {
		utils.Fatal(err)
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		utils.Fatal(err)
	}

	exeOld := exe + ".old"
	utils.CheckExistAndDelete(exeOld)

	if err = os.Rename(exe, exeOld); err != nil {
		permissionError(err)
	utils.PrintSuccess("Successfully updated Lumefy to v" + tagName)

	switch runtime.GOOS {
	case "windows":
		err = utils.Unzip(location, utils.GetExecutableDir())

	case "linux", "darwin":
		err = exec.Command("tar", "-xzf", location, "-C", utils.GetExecutableDir()).Run()
	}
	if err != nil {
		os.Rename(exeOld, exe)
		permissionError(err)
	}

	utils.CheckExistAndDelete(exeOld)
	utils.PrintSuccess("Successfully updated Spicetify to v" + tagName)
	return true
}

func permissionError(err error) {
	utils.PrintInfo("If fatal error is \"Permission denied\", please check read/write permission of Lumefy executable directory.")
	utils.PrintInfo("However, if you used a package manager to install Lumefy, please upgrade by using the same package manager.")
	utils.Fatal(err)
}
