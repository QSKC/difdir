package main

import (
	"fmt"
	"io/fs"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 3 {
		usage()
		fmt.Fprintf(os.Stderr, "Wrong Number of Arguments, Just Wrong Dude!\n")
		os.Exit(1)
	}

	var path1 string = os.Args[1]
	var path2 string = os.Args[2]

	entriesOfPath1, err := os.ReadDir(path1)
	check(err)

	entriesOfPath2, err := os.ReadDir(path2)
	check(err)

	var longerList []fs.DirEntry
	var otherList []fs.DirEntry

	if len(entriesOfPath1) > len(entriesOfPath2) {
		longerList = entriesOfPath1
		otherList = entriesOfPath2
	} else {
		longerList = entriesOfPath2
		otherList = entriesOfPath1
	}
	differing_files_in_path := make([]string, 1)
	for i := 0; i < len(longerList)-1; i++ {
		if len(longerList) != len(otherList) {
			fmt.Println()
			fmt.Fprintf(os.Stderr, "directories contents do not match! one is shorter than the other!\n\n")
			// printDirContent(longerList)
			// fmt.Println("\n+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+\n")
			// printDirContent(otherList)
			printDir(entriesOfPath1, entriesOfPath2)
			return
		}
		if strings.Compare(longerList[i].Name(), otherList[i].Name()) == 0 {
			fmt.Println("Files with same name found within given directories!")
			// fmt.Println(longerList[i].Name())
			// fmt.Println(otherList[i].Name())
			printDir(entriesOfPath1, entriesOfPath2)
		} else {
			// fmt.Println(longerList[i].Name())
			stringified_fileName := longerList[i].Name()
			differing_files_in_path = append(differing_files_in_path, stringified_fileName)
			fmt.Println("some of the file names do not match the file names in the other directory!")
			// fmt.Printf("%s\n", differing_files_in_path[i])
			printDir(entriesOfPath1, entriesOfPath2)
		}
	}

}

func usage() {
	fmt.Println("Usage: difdir {path1} {path2} [-r]")
}

func printDirContent(list []fs.DirEntry) {
	for i := range list {
		fmt.Println(list[i])
	}
}

func printDir(d1 []fs.DirEntry, d2 []fs.DirEntry) {

	for dir := range d1 {
		fmt.Println(d1[dir])
	}

	fmt.Println()
	fmt.Println("+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+")
	fmt.Println()
	for dir := range d2 {
		fmt.Println(d2[dir])
	}
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}
