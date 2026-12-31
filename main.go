package main

import (
	"fmt"
	"os"
	"path/filepath"
	"io/fs"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Must provide a text pattern and at least 1 file/directory path")
		return
	}

	pattern := os.Args[1]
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
			dir_output, dir_err := readDir(path, pattern)
			if dir_err != nil {
				fmt.Println(err)
				continue
			}
			output += dir_output
		case file_type.IsRegular():
			output += readFile(path, pattern)
		default:	
			fmt.Printf("File path %v is neither a directory nor a regular file", path)
		}
	}

	fmt.Println(output)
}

func readDir(file_path string, pattern string) (string, error) {
	var output string

	err := filepath.WalkDir(file_path, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return  err
		}

		file_info, info_err := d.Info()
		if info_err != nil {
			return err
		}

		if file_info.Mode().IsRegular() {
			output += readFile(path, pattern)
		}		
		return nil
	})
	
	return output, err
}

func readFile(file_path string, pattern string) string {
	return ""
}
