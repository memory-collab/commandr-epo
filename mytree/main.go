package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)


func main() {
	path , err := readPath()
	if err != nil {
		log.Fatal(err)
	}
	lower := 0
	work(path, lower)

}


func readPath() (string, error) {
	if len(os.Args) < 2 {
		return os.Getwd()
	} else {
		return os.Args[1], nil
	}
}

func readDir(path string) ([]os.DirEntry) {
	files, err := os.ReadDir(path)
	if err != nil {
	log.Fatal(err)
	}
	return files
}

func writeFile(file os.DirEntry, lower int) {
	indent := " " 
	indent = strings.Repeat(indent, lower*4) + file.Name()
	fmt.Println(indent)
}

func work (path string, lower int) {
	files := readDir(path)
	for _, file := range files {
		writeFile(file, lower)
		if file.IsDir() {
			childPath := filepath.Join(path, file.Name())
			work(childPath, lower + 1)
		}
	}
}