package main

import "os"
import "sort"

func sortedDirEntries(root string) []os.DirEntry {

	entries, err := os.ReadDir(root)
	if err == nil {

		sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
		return entries

	} else {
		return nil
	}

}
