// Package main contains the first exercise for advent of code
package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
)

func main() {
	fileName := os.Args[1]
	fileContent, err := getAllLinesFromFile(fileName)
	if err != nil {
		log.Fatal(err)
	}
	pattern := []rune{'r', 'o', 'y', 'g', 'b', 'v'}
	program := fileContent[0]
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
	fmt.Println(movementSum)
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
