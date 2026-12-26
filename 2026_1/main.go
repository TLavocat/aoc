// Package main contains the first exercise for advent of code
package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"sort"
	"strconv"
)

func main() {
	fileName := os.Args[1]
	fileContent, err := getAllLinesFromFile(fileName)
	if err != nil {
		log.Fatal(err)
	}
	items, err := fileContentToItems(fileContent)
	if err != nil {
		log.Fatal(err)
	}
	countedItems := countItems(items)
	sortedItemsByCount := sortItemsByCount(countedItems)
	// final multiplication
	result := 1
	for _, v := range sortedItemsByCount[:3] {
		result *= v
	}
	fmt.Println(result)
	result = 1
	for _, v := range sortedItemsByCount[len(sortedItemsByCount)-3:] {
		result *= v
	}
	fmt.Println(result)
}

func sortItemsByCount(countedItems map[int]int) []int {
	items := make([]int, 0, len(countedItems))
	for k := range countedItems {
		items = append(items, k)
	}
	sort.Slice(items, func(i int, j int) bool {
		return countedItems[items[i]] > countedItems[items[j]]
	})
	return items
}

func fileContentToItems(fileContent []string) ([]int, error) {
	items := make([]int, 0)
	for _, v := range fileContent {
		if v != "" {
			intV, err := strconv.Atoi(v)
			if err != nil {
				return nil, err
			}
			items = append(items, intV)
		}
	}
	return items, nil
}

func countItems(allItems []int) map[int]int {
	countedItems := make(map[int]int)
	for _, v := range allItems {
		_, vInMap := countedItems[v]
		if vInMap {
			countedItems[v] = countedItems[v] + 1
		} else {
			countedItems[v] = 1
		}
	}
	return countedItems
}

func getAllLinesFromFile(inputFileName string) ([]string, error) {
	file, err := os.Open(inputFileName) // For read access.
	if err != nil {
		return nil, err
	}
	defer func() {
		err := file.Close()
		if err != nil {
			fmt.Println(err)
		}
	}()
	return extractFileContent(file)
}

func extractFileContent(file *os.File) ([]string, error) {
	fileContent := make([]string, 1)
	fileContent[0] = ""
	currentLine := 0
	data := make([]byte, 100)
	for bytesRead, err := file.Read(data); bytesRead > 0 && err != io.EOF; bytesRead, err = file.Read(data) {
		if err != nil {
			return nil, err
		}

		for i := range bytesRead {
			if data[i] != '\n' {
				fileContent[currentLine] = fmt.Sprintf("%s%c", fileContent[currentLine], data[i])
			} else {
				currentLine += 1
				fileContent = append(fileContent, "")
			}
		}

	}
	return fileContent, nil
}
