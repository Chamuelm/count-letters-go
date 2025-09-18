package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"runtime"
	"sync"
)

func count_letters_concurrent(filePath string) {
	linesCh, err := readLines(filePath)
	if err != nil {
		panic(fmt.Sprintf("Failed reading file: %s", err.Error()))
	}

	// unbuffered channel for bumping the counters in the map
	// unbuffered so we won't have races in the map bumps
	bumpsCh := make(chan byte)
	counterBumpsWorkerDoneCh := make(chan bool)

	goRutinesNum := runtime.NumCPU()

	letterCounts := map[byte]int{}
	wg := sync.WaitGroup{}

	// This worker is running on unbuffered channel (bumpsCh) and bumps the letterCount map
	// This is not buffered since we want to handle each char at a time so we won't have races
	// while changing the map
	go bumpCountsMapWorker(bumpsCh, letterCounts, counterBumpsWorkerDoneCh)

	wg.Add(goRutinesNum)
	for range goRutinesNum {
		go linesParser(linesCh, bumpsCh, wg.Done)
	}
	wg.Wait()

	// All lines are fed into the channel
	close(bumpsCh)

	fmt.Printf("Finished parsing all lines\n")

	fmt.Printf("Waiting for the counter bumps worker to finish\n")
	<-counterBumpsWorkerDoneCh
	close(counterBumpsWorkerDoneCh)

	fmt.Printf("Printing counts!\n")

	for i := range 'z' - 'a' + 1 {
		c := 'a' + i
		cByte := byte(c)
		fmt.Printf("%s: %d\n", string([]byte{cByte}), letterCounts[cByte])
	}
}

func linesParser(linesCh chan []byte, bumpsCh chan byte, doneFN func()) {
	fmt.Printf("Started line parser worker\n")
	for {
		line, ok := <-linesCh
		if !ok {
			fmt.Printf("No more lines to process, worker finished!\n")
			doneFN()
			return
		}

		for _, c := range line {
			if c == '\n' {
				continue
			}

			lowered := bytes.ToLower([]byte{c})
			c = lowered[0]

			bumpsCh <- c
		}
	}
}

func readLines(filePath string) (chan []byte, error) {
	fmt.Printf("Reading file %s\n", filePath)

	inputFile, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("Failed opening file `%s`, error: %w", filePath, err)
	}

	linesCh := make(chan []byte)

	scanner := bufio.NewScanner(inputFile)
	go func() {
		for scanner.Scan() {
			line := bytes.Clone(scanner.Bytes())
			linesCh <- line
		}

		close(linesCh)
		inputFile.Close()
	}()

	return linesCh, nil
}

func bumpCountsMapWorker(bytesChan chan byte, countsMap map[byte]int, done chan bool) {
	fmt.Printf("Started counts bumper worker\n")
	for {
		c, ok := <-bytesChan
		if !ok {
			fmt.Printf("BumpCountsMap worker finished!\n")
			done <- true
			return
		}

		bumpCountsMap(countsMap, c)
	}
}

// Warning! Should not be used concurrently
func bumpCountsMap(countsMap map[byte]int, c byte) {
	if _, exists := countsMap[c]; !exists {
		countsMap[c] = 0
	}

	countsMap[c]++
}
