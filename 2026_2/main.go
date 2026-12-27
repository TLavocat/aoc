// Package main contains the first exercise for advent of code
package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"sort"
)

func main() {
	fileName := os.Args[1]
	fileContent, err := getAllLinesFromFile(fileName)
	if err != nil {
		log.Fatal(err)
	}
	pattern := []rune{'r', 'o', 'y', 'g', 'b', 'v'}
	program := fileContent[0]
	movementSum := programDistance(program, pattern)
	fmt.Printf("base distance: %d\n", movementSum)
	items := countItems(program)
	program, err = reorgToMaximizeDistance(items, pattern)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("reorg program: %s\n", program)
	movementSum = programDistance(program, pattern)
	fmt.Printf("reorg distance: %d\n", movementSum)
}

func programDistance(program string, pattern []rune) int {
	movementSum := 0
	prevPosition := 'r'
	for _, instruction := range program {
		movement, err := next(prevPosition, pattern, instruction)
		if err != nil {
			log.Fatal(err)
		}
		movementSum += movement
		prevPosition = instruction
	}
	return movementSum
}

func reorgToMaximizeDistance(itemsBudget map[rune]int, pattern []rune) (string, error) {
	prevPosition := 'r'
	foundCandidate := true
	ret := ""
	for foundCandidate {
		foundCandidate = false
		distancesFromPosition, err := distanceScores(prevPosition, pattern)
		if err != nil {
			return "", err
		}
		sortedDistances := sortItemsByCount(distancesFromPosition)
		for _, nextBestCandidate := range sortedDistances {
			bestCandidateBudget := itemsBudget[nextBestCandidate]
			if bestCandidateBudget > 0 {
				itemsBudget[nextBestCandidate] = bestCandidateBudget - 1
				prevPosition = nextBestCandidate
				ret = fmt.Sprintf("%s%c", ret, nextBestCandidate)
				foundCandidate = true
				break
			}
		}
	}
	return ret, nil
}

func countItems(allItems string) map[rune]int {
	countedItems := make(map[rune]int)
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

func sortItemsByCount[k comparable](countedItems map[k]int) []k {
	items := make([]k, 0, len(countedItems))
	for k := range countedItems {
		items = append(items, k)
	}
	sort.Slice(items, func(i int, j int) bool {
		return countedItems[items[i]] > countedItems[items[j]]
	})
	return items
}

func distanceScores(current rune, pattern []rune) (map[rune]int, error) {
	currentPos, err := search(current, pattern)
	if err != nil {
		return nil, err
	}
	baseScore := len(pattern)
	ret := make(map[rune]int)
	for _, rune := range pattern {
		runePos, err := search(rune, pattern)
		if err != nil {
			return nil, err
		}
		distanceFromPosToRune := runePos - currentPos
		if runePos < currentPos {
			distanceFromPosToRune = runePos + baseScore - currentPos
		}
		if distanceFromPosToRune == 0 {
			ret[rune] = baseScore
		} else {
			ret[rune] = distanceFromPosToRune
		}
	}
	return ret, nil
}

func next(current rune, pattern []rune, wanted rune) (int, error) {
	currentPos, err := search(current, pattern)
	if err != nil {
		return 0, err
	}
	wantedPos, err := search(wanted, pattern)
	if err != nil {
		return 0, err
	}
	if wantedPos > currentPos {
		return wantedPos - currentPos, nil
	}
	return (len(pattern) - currentPos) + wantedPos, nil
}

func search(color rune, pattern []rune) (int, error) {
	for i, v := range pattern {
		if v == color {
			return i, nil
		}
	}
	return 0, errors.New("not found")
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
