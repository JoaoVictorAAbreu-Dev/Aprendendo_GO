package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Snapshot map[string]string

type Diff struct {
	Added    []string `json:"added"`
	Removed  []string `json:"removed"`
	Changed  []string `json:"changed"`
	Unchanged []string `json:"unchanged"`
}

func main() {
	var leftPath string
	var rightPath string
	var jsonOutput bool

	flag.StringVar(&leftPath, "left", "", "first directory")
	flag.StringVar(&rightPath, "right", "", "second directory")
	flag.BoolVar(&jsonOutput, "json", false, "output diff as json")
	flag.Parse()

	if leftPath == "" || rightPath == "" {
		usage()
		os.Exit(1)
	}

	leftSnapshot, err := buildSnapshot(leftPath)
	if err != nil {
		exitErr(err)
	}
	rightSnapshot, err := buildSnapshot(rightPath)
	if err != nil {
		exitErr(err)
	}

	diff := compare(leftSnapshot, rightSnapshot)
	if jsonOutput {
		printJSON(diff)
		return
	}
	printText(diff)
}

func usage() {
	fmt.Println("uso: go run . -left <dir> -right <dir> [-json]")
}

func buildSnapshot(root string) (Snapshot, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s nao e diretório", root)
	}

	snapshot := make(Snapshot)
	err = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}

		hash, err := fileHash(path)
		if err != nil {
			return err
		}

		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}

		snapshot[filepath.ToSlash(rel)] = hash
		return nil
	})
	if err != nil {
		return nil, err
	}

	return snapshot, nil
}

func fileHash(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return "", err
	}

	return hex.EncodeToString(hasher.Sum(nil)), nil
}

func compare(left, right Snapshot) Diff {
	diff := Diff{
		Added:    make([]string, 0),
		Removed:  make([]string, 0),
		Changed:  make([]string, 0),
		Unchanged: make([]string, 0),
	}

	seen := make(map[string]struct{})
	for path, leftHash := range left {
		seen[path] = struct{}{}
		rightHash, ok := right[path]
		if !ok {
			diff.Removed = append(diff.Removed, path)
			continue
		}
		if leftHash != rightHash {
			diff.Changed = append(diff.Changed, path)
			continue
		}
		diff.Unchanged = append(diff.Unchanged, path)
	}

	for path := range right {
		if _, ok := seen[path]; ok {
			continue
		}
		diff.Added = append(diff.Added, path)
	}

	sort.Strings(diff.Added)
	sort.Strings(diff.Removed)
	sort.Strings(diff.Changed)
	sort.Strings(diff.Unchanged)
	return diff
}

func printText(diff Diff) {
	fmt.Println("added:")
	printLines(diff.Added)
	fmt.Println("removed:")
	printLines(diff.Removed)
	fmt.Println("changed:")
	printLines(diff.Changed)
	fmt.Println("unchanged:")
	printLines(diff.Unchanged)
}

func printLines(items []string) {
	if len(items) == 0 {
		fmt.Println("  - none")
		return
	}
	for _, item := range items {
		fmt.Println("  -", item)
	}
}

func printJSON(diff Diff) {
	data, _ := json.MarshalIndent(diff, "", "  ")
	fmt.Println(string(data))
}

func exitErr(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}

