// Package main contains the exercises for advent of code
package main

import (
	"fmt"
	"io"
	"log"
	"os"
)

type Coordinates[A comparable, B comparable] struct {
	x A
	y B
}

func main() {
	fileName := os.Args[1]
	fileContent, err := getAllLinesFromFile(fileName)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(countAllSquaresInForest(fileContent))
}

func countAllSquaresInForest(forestMap []string) int {
	totalNumber := 0
	for y, line := range forestMap {
		for x := range line {
			place := Coordinates[int, int]{x: x, y: y}
			if hasTree(place, forestMap) {
				totalNumber += countSquaresFromThisTree(place, forestMap)
			}
		}
	}
	return totalNumber
}

// moves left to right, top to bottom, never looks in the past
func countSquaresFromThisTree(thisTree Coordinates[int, int], forestMap []string) int {
	squares := 0
	line := forestMap[thisTree.y]
	otherTreesInLine := getOtherTreesPositionsInLine(thisTree.x, line)
	for _, otherTreeX := range otherTreesInLine {
		displacementRequired := +(otherTreeX - thisTree.x)
		diagonalPlace := Coordinates[int, int]{x: otherTreeX, y: thisTree.y + displacementRequired}
		bottomPlace := Coordinates[int, int]{x: thisTree.x, y: thisTree.y + displacementRequired}
		diagonalHasTree := hasTree(diagonalPlace, forestMap)
		bottomHasTree := hasTree(bottomPlace, forestMap)
		if bottomHasTree && diagonalHasTree {
			squares += 1
		}
	}
	return squares
}

func getOtherTreesPositionsInLine(from int, line string) []int {
	positions := make([]int, 0)
	for i, r := range line {
		if i <= from {
			continue
		}
		if r == '#' {
			positions = append(positions, i)
		}
	}
	return positions
}

func hasTree(position Coordinates[int, int], forestMap []string) bool {
	if position.y >= len(forestMap) {
		return false
	}
	if position.x >= len(forestMap[position.y]) {
		return false
	}
	line := forestMap[position.y]
	place := rune(line[position.x])
	return place == '#'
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
