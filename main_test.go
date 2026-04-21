package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	a := generateRandomElements(5)
	if len(a) != 5 {
		t.Fail()
	}

	b := generateRandomElements(0)
	if len(b) != 0 {
		t.Fail()
	}
}

func TestMaximum(t *testing.T) {
	if maximum([]int{}) != 0 {
		t.Fail()
	}

	if maximum([]int{3}) != 3 {
		t.Fail()
	}

	if maximum([]int{1, 2, 5, 3}) != 5 {
		t.Fail()
	}
}

func TestMaxChunks(t *testing.T) {
	if maxChunks([]int{}) != 0 {
		t.Fail()
	}

	if maxChunks([]int{7}) != 7 {
		t.Fail()
	}

	if maxChunks([]int{1, 9, 3, 4}) != 9 {
		t.Fail()
	}
}
