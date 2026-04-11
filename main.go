package main

import (
	"flag"
)

func main() {
	var folder string
	var email string
	flag.StringVar(&folder, "add", "", "Add a new folder to scan the repositories")
	flag.StringVar(&email, "email", "youremail@gmail.com", "Email to scan")
	flag.Parse()

	if folder != "" {
		scan(folder)
		return
	}

	stats(email)
}
