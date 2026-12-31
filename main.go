package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Must provide a text pattern and at least 1 file/directory path")
		return
	}

	// pattern := os.Args[1]
	paths := os.Args[2:]
	var output string

	for _, path := range paths {
		file_info, err := os.Stat(path)
		if err != nil {
			fmt.Println(err)
			continue
		}

		switch file_type := file_info.Mode(); {
		case file_type.IsDir():
			output += readDir(path)
		case file_type.IsRegular():
			output += readFile(path)
		default:	
			fmt.Printf("File path %v is neither a directory nor a regular file", path)
		}
	}
}

func readFile(path string) string {
	return ""
}

func readDir(path string) string {
	return ""
}
