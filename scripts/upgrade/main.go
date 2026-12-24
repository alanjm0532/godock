package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const configFile = "mygo.json"

var versionPattern = regexp.MustCompile(`("version"\s*:\s*")([^"\r\n]+)(")`)
var semverPattern = regexp.MustCompile(`^([0-9]+)\.([0-9]+)\.([0-9]+)$`)

func main() {
	if err := upgrade(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func upgrade() error {
	root, err := gitOutput("rev-parse", "--show-toplevel")
	if err != nil {
		return fmt.Errorf("find repository root: %w", err)
	}
	if err = os.Chdir(root); err != nil {
		return fmt.Errorf("change to repository root: %w", err)
	}

	if status, statusErr := gitOutput("status", "--porcelain"); statusErr != nil {
		return fmt.Errorf("check working tree: %w", statusErr)
	} else if status != "" {
		return errors.New("the working tree has uncommitted changes, commit or clean them before upgrading")
	}

	branch, err := gitOutput("symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil || branch == "" {
		return errors.New("HEAD is detached, so the branch to push cannot be determined")
	}

	config, err := os.ReadFile(configFile)
	if err != nil {
		return fmt.Errorf("read %s: %w", configFile, err)
	}

	match := versionPattern.FindStringSubmatchIndex(string(config))
	if match == nil {
		return fmt.Errorf("%s does not contain a version field", configFile)
	}
	if len(versionPattern.FindAllStringIndex(string(config), -1)) != 1 {
		return fmt.Errorf("%s must contain exactly one version field", configFile)
	}

	version := string(config[match[4]:match[5]])
	parts := semverPattern.FindStringSubmatch(version)
	if parts == nil {
		return fmt.Errorf("the version in mygo.json must use major.minor.patch format, got %s", version)
	}
	patch, err := strconv.ParseUint(parts[3], 10, 64)
	if err != nil || patch == ^uint64(0) {
		return fmt.Errorf("cannot increment the patch version: %s", version)
	}

	nextVersion := parts[1] + "." + parts[2] + "." + strconv.FormatUint(patch+1, 10)
	tag := "v" + nextVersion
	if _, err = gitOutput("show-ref", "--tags", "--verify", "--quiet", "refs/tags/"+tag); err == nil {
		return fmt.Errorf("tag %s already exists", tag)
	}

	updated := versionPattern.ReplaceAllString(string(config), "${1}"+nextVersion+"${3}")
	if err = writeFileAtomically(configFile, []byte(updated)); err != nil {
		return fmt.Errorf("update %s: %w", configFile, err)
	}

	if err = runGit("add", configFile); err != nil {
		return fmt.Errorf("stage %s: %w", configFile, err)
	}
	if err = runGit("commit", "-m", "release "+tag); err != nil {
		return fmt.Errorf("commit %s: %w", tag, err)
	}
	if err = runGit("tag", "-a", tag, "-m", "Release "+tag); err != nil {
		return fmt.Errorf("create tag %s: %w", tag, err)
	}
	if err = runGit("push", "origin", branch, tag); err != nil {
		return fmt.Errorf("push %s and %s: %w", branch, tag, err)
	}

	fmt.Printf("Published %s.\n", tag)
	return nil
}

func gitOutput(args ...string) (string, error) {
	command := exec.Command("git", args...) //nolint:gosec // arguments are fixed by the upgrade workflow
	output, err := command.Output()
	if err != nil {
		var exitError *exec.ExitError
		if errors.As(err, &exitError) && len(exitError.Stderr) > 0 {
			return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), strings.TrimSpace(string(exitError.Stderr)))
		}
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return strings.TrimSpace(string(output)), nil
}

func runGit(args ...string) error {
	command := exec.Command("git", args...) //nolint:gosec // arguments are fixed by the upgrade workflow
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return nil
}

func writeFileAtomically(path string, contents []byte) (err error) {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}

	temporary, err := os.CreateTemp(filepath.Dir(path), ".mygo-upgrade-*")
	if err != nil {
		return err
	}
	temporaryPath := temporary.Name()
	defer func() {
		removeErr := os.Remove(temporaryPath)
		if err == nil && removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			err = removeErr
		}
	}()

	if err = temporary.Chmod(info.Mode().Perm()); err != nil {
		return errors.Join(err, temporary.Close())
	}
	if _, err = temporary.Write(contents); err != nil {
		return errors.Join(err, temporary.Close())
	}
	if err = temporary.Close(); err != nil {
		return err
	}
	if err = os.Rename(temporaryPath, path); err != nil {
		return err
	}
	return nil
}
