package main

import (
	"bufio"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
)

func isDirExists(d string) bool {
	s, err := os.Stat(d)
	if err != nil {
		if os.IsNotExist(err) {
			return false
		}
		return false
	}
	return s.IsDir()
}

func basename(path, suffix string) string {
	name := filepath.Base(path)

	if suffix != "" && strings.HasSuffix(name, suffix) {
		name = name[:len(name)-len(suffix)]
	}

	return name
}

func cloneRepo(addr string) error {
	if addr == "" {
		return errors.New("empty repository address")
	}

	var err error
	var result *url.URL

	result, err = url.Parse(addr)
	if err != nil {
		return err
	}

	pwd := os.Getenv("PWD")
	workDir := pwd + path.Dir(result.Path)
	repoDir := workDir + "/" + basename(result.Path, ".git")

	if isDirExists(repoDir) {
		return nil
	}
	if !isDirExists(workDir) {
		os.MkdirAll(workDir, 0755)
	}

	cmd := exec.Command("git", "clone", addr)
	cmd.Dir = workDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	ColorLog("INFO", fmt.Sprintf("Cloning: %s", cmd.String()))

	err = cmd.Run()
	if cmd.ProcessState.Success() {
		ColorLog("INFO", fmt.Sprintf("Successful clone\n"))
	} else {
		ColorLog("ERROR", fmt.Sprintf("Failed clone\n"))
	}
	return err
}

func main() {
	if len(os.Args) <= 1 {
		fmt.Fprintf(os.Stderr, "Usage: %s <file-name-of-urls>\n", os.Args[0])
		os.Exit(1)
	}

	urlFile, err := os.Open(os.Args[1])
	if err != nil {
		panic(err.Error())
	}
	scanner := bufio.NewScanner(urlFile)
	for scanner.Scan() {
		cloneRepo(scanner.Text())
	}
}
