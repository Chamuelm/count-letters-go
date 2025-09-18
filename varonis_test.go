package main

import "testing"

const (
	smallFileName = "input.txt"
	largeFileName = "large_input.txt"
)

func BenchmarkSmallFileNaive(b *testing.B) {
	for b.Loop() {
		count_letters_naive(smallFileName)
	}
}

func BenchmarkSmallFileConcurrent(b *testing.B) {
	for b.Loop() {
		count_letters_concurrent(smallFileName)
	}
}

func BenchmarkLargeFileNaive(b *testing.B) {
	for b.Loop() {
		count_letters_naive(largeFileName)
	}
}

func BenchmarkLargeFileConcurrent(b *testing.B) {
	for b.Loop() {
		count_letters_concurrent(largeFileName)
	}
}
