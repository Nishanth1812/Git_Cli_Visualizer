package main

import (
	"flag"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
)

func main() {
	var folder string
	var email string
	var list bool
	var remove string
	flag.StringVar(&folder, "add", "", "Add a new folder to scan the repositories")
	flag.StringVar(&email, "email", "youremail@gmail.com", "Email to scan")
	flag.StringVar(&remove, "remove", "", "Remove a repository path from the saved list")
	flag.BoolVar(&list, "list", false, "List saved repositories")
	flag.Parse()

	if folder != "" {
		scan(folder)
		return
	}

	if remove != "" {
		filePath := getDotFilePath()
		repos := parseFileLinesToSlice(filePath)
		if len(repos) == 0 {
			fmt.Printf("No repositories saved in %s\n", filePath)
			return
		}

		target, err := filepath.Abs(remove)
		if err != nil {
			target = filepath.Clean(remove)
		} else {
			target = filepath.Clean(target)
		}

		var kept []string
		found := false
		for _, r := range repos {
			if r == "" {
				continue
			}
			rp := r
			if abs, err := filepath.Abs(r); err == nil {
				rp = filepath.Clean(abs)
			} else {
				rp = filepath.Clean(r)
			}

			equal := false
			if runtime.GOOS == "windows" {
				equal = strings.EqualFold(rp, target)
			} else {
				equal = rp == target
			}

			if equal {
				found = true
				continue
			}
			kept = append(kept, r)
		}

		if !found {
			fmt.Printf("Path not found in %s\n", filePath)
			return
		}

		dumpStringsSliceToFile(kept, filePath)
		fmt.Printf("Removed %s\n", target)
		return
	}

	if list {
		filePath := getDotFilePath()
		repos := parseFileLinesToSlice(filePath)
		if len(repos) == 0 {
			fmt.Printf("No repositories saved in %s\n", filePath)
			return
		}
		fmt.Printf("Saved repositories (%s):\n", filePath)
		for _, r := range repos {
			fmt.Println(r)
		}
		return
	}

	stats(email)
}
