package count

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Tracked reads the files that git tracks in the folder and that match the patterns, and all of its Rust files. One that is gone from the disk is left out.
func Tracked(folder string, patterns []string) (Project, error) {
	chosen, err := tracked(folder, patterns)
	if err != nil {
		return Project{}, err
	}
	rust, err := tracked(folder, []string{"*.rs"})
	return Project{chosen, rust}, err
}

func tracked(folder string, patterns []string) ([]Text, error) {
	list, err := git(folder, append([]string{"ls-files", "-z", "--"}, patterns...)...)
	if err != nil {
		return nil, err
	}
	var files []Text
	for path := range strings.SplitSeq(strings.TrimSuffix(list, "\x00"), "\x00") {
		body, err := readRegular(filepath.Join(folder, filepath.FromSlash(path)))
		if err != nil {
			return nil, err
		}
		files = append(files, Text{Path: path, Body: body})
	}
	return files, nil
}

// readRegular gives nothing for a file that is gone and for a folder, which is how git lists a submodule.
func readRegular(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) || err == nil && !info.Mode().IsRegular() {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

// Cloned reads the matching files of a repository at a tag, from a clone that is gone afterwards.
func Cloned(repository, tag string, patterns []string) (project Project, err error) {
	folder, err := os.MkdirTemp("", "yardstick-")
	if err != nil {
		return Project{}, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(folder)) }()
	if _, err := git(folder, "clone", "--quiet", "--depth=1", "--branch="+tag, "--", repository, "."); err != nil {
		return Project{}, err
	}
	return Tracked(folder, patterns)
}

func git(folder string, args ...string) (string, error) {
	command := exec.Command("git", args...)
	command.Dir = folder
	command.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	var problem strings.Builder
	command.Stderr = &problem
	out, err := command.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(problem.String()))
	}
	return string(out), nil
}
