package project

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

// Change is a project file that has been built and checked but not written, so
// the caller can validate its effect first.
type Change struct {
	Project Project
	path    string
	data    []byte
}

// Write saves the file.
func (c Change) Write() error {
	if err := os.MkdirAll(filepath.Dir(c.path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(c.path, c.data, 0o644)
}

func (s Store) change(name string, data []byte) (Change, error) {
	p, err := s.resolve(name, data)
	return Change{Project: p, path: s.File(name), data: data}, err
}

func (s Store) read(name string) ([]byte, error) {
	if err := checkName("project", name); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(s.File(name))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return data, err
}

// Add appends entries to a project, creating it if needed. Existing text,
// comments included, is left alone. Paths already listed are skipped.
func (s Store) Add(name string, entries []Entry) (Change, error) {
	data, err := s.read(name)
	if err != nil {
		return Change{}, err
	}
	var f file
	if err := parse(s.File(name), data, &f); err != nil {
		return Change{}, err
	}
	have := map[string]bool{}
	for _, entry := range f.Repos {
		have[s.Expand(entry.Path)] = true
	}
	buf := bytes.NewBuffer(data)
	for _, entry := range entries {
		if entry.Name != "" {
			if err := checkName("repo", entry.Name); err != nil {
				return Change{}, err
			}
		}
		full := s.Expand(entry.Path)
		if have[full] {
			continue
		}
		have[full] = true
		entry.Path = s.Abbreviate(full)
		if buf.Len() > 0 {
			if !bytes.HasSuffix(buf.Bytes(), []byte("\n")) {
				buf.WriteByte('\n')
			}
			buf.WriteByte('\n')
		}
		buf.WriteString("[[repos]]\n")
		encoder := toml.NewEncoder(buf)
		encoder.Indent = ""
		if err := encoder.Encode(entry); err != nil {
			return Change{}, err
		}
	}
	return s.change(name, buf.Bytes())
}

// Remove drops the entry for target, which is a path or a repo name.
func (s Store) Remove(name, target, path string) (Change, error) {
	p, err := s.Load(name)
	if err != nil {
		return Change{}, err
	}
	// A repo's name wins over a same-named folder in the current directory.
	wanted := map[string]bool{}
	for _, repo := range p.Repos {
		if repo.Name == target {
			wanted[repo.Path] = true
		}
	}
	if len(wanted) == 0 {
		wanted[s.Expand(target)], wanted[path] = true, true
	}
	var drop []int
	for i, entry := range p.Entries {
		if wanted[s.Expand(entry.Path)] || entry.Name == target {
			drop = append(drop, i)
		}
	}
	if len(drop) == 0 {
		return Change{}, fmt.Errorf("project %s has no entry for %q (a repo matched by a wildcard goes when the wildcard does)", name, target)
	}
	data, err := s.read(name)
	if err != nil {
		return Change{}, err
	}
	head, blocks := split(string(data))
	if len(blocks) != len(p.Entries) {
		return Change{}, fmt.Errorf("%s: not written as [[repos]] tables; edit it by hand", s.File(name))
	}
	out := head
	for i, block := range blocks {
		if !slices.Contains(drop, i) {
			out += block
		}
	}
	return s.change(name, []byte(out))
}

// split cuts a file before each [[repos]] table. Comment lines directly above
// a table belong to it.
func split(text string) (head string, blocks []string) {
	lines := strings.SplitAfter(text, "\n")
	var starts []int
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "[[repos]]") {
			for i > 0 && strings.HasPrefix(strings.TrimSpace(lines[i-1]), "#") {
				i--
			}
			starts = append(starts, i)
		}
	}
	if len(starts) == 0 {
		return text, nil
	}
	for n, start := range starts {
		end := len(lines)
		if n+1 < len(starts) {
			end = starts[n+1]
		}
		blocks = append(blocks, strings.Join(lines[start:end], ""))
	}
	return strings.Join(lines[:starts[0]], ""), blocks
}

// Delete removes a project's file, even one that no longer parses.
func (s Store) Delete(name string) error {
	if err := checkName("project", name); err != nil {
		return err
	}
	err := os.Remove(s.File(name))
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("no project %q", name)
	}
	return err
}
