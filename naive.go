package main

import (
	"bytes"
	"fmt"
	"os"
)

func count_letters_naive(filePath string) {
	fileContent, err := os.ReadFile(filePath)
	if err != nil {
		panic(fmt.Sprintf("Failed reading file: %s", err.Error()))
	}

	letterCounts := make(map[byte]int, 26)
	for i := range 'z' - 'a' + 1 {
		c := 'a' + i
		letterCounts[byte(c)] = 0
	}

	for _, c := range fileContent {
		if c == '\n' {
			continue
		}

		c = bytes.ToLower([]byte{c})[0]

		letterCounts[c]++
	}

	for i := range 'z' - 'a' + 1 {
		c := 'a' + i
		cByte := byte(c)
		fmt.Printf("%s: %d\n", string([]byte{cByte}), letterCounts[cByte])
	}
}
