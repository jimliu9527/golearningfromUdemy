package main

import (
	"bufio"
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

func Test_isPrime(t *testing.T) {

	tests := []struct {
		name            string
		testNum         int
		result          bool
		expectedMessage string
	}{
		{"prime number", 11, true, "11 is a prime number"},
		{"not prime number", 10, false, "10 is not a prime number because it is divisible by 2"},
		{"0 number", 0, false, "0 is not prime, by definition"},
		{"1 number", 1, false, "1 is not prime, by definition"},
		{"negative number", -1, false, "Negative number is not prime by definition"},
	}

	for _, test := range tests {
		gotResult, gotMessage := isPrime(test.testNum)

		if gotMessage != test.expectedMessage {
			t.Errorf("got '%s' but want '%s'", gotMessage, test.expectedMessage)
		}

		if test.result && !gotResult {
			t.Errorf("got '%v' but want '%v'", test.result, gotResult)
		}
	}
}

func Test_prompt(t *testing.T) {
	// save a copy of os.Stdout
	oldOut := os.Stdout

	r, w, _ := os.Pipe()

	os.Stdout = w

	prompt()

	_ = w.Close()

	os.Stdout = oldOut

	out, _ := io.ReadAll(r)

	if string(out) != "-> " {
		t.Errorf("incorrect prompt: expect -> but got %s", string(out))
	}
}

func Test_intro(t *testing.T) {
	oldOut := os.Stdout

	r, w, _ := os.Pipe()

	os.Stdout = w

	intro()

	_ = w.Close()

	os.Stdout = oldOut

	out, _ := io.ReadAll(r)

	if !strings.Contains(string(out), "Enter a whole number") {
		t.Errorf("intro text not correct %s", string(out))
	}
}

func Test_checkNumber(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"zero", "0", "0 is not prime, by definition"},
		{"one", "1", "1 is not prime, by definition"},
		{"negative number", "-1", "Negative number is not prime by definition"},
		{"prime number", "11", "11 is a prime number"},
		{"not prime number", "12", "12 is not a prime number because it is divisible by 2"},
		{"three", "three", "Please enter a whole number"},
		{"quite", "q", ""},
		{"QUIT", "Q", ""},
		{"chinese", "好", "Please enter a whole number"},
		{"decimal", "1.111", "Please enter a whole number"},
	}

	for _, test := range tests {
		input := strings.NewReader(test.input)
		reader := bufio.NewScanner(input)
		res, _ := checkNumber(reader)

		if !strings.EqualFold(res, test.expected) {
			t.Errorf("%s: expected %s, but got %s", test.name, test.expected, res)
		}
	}
}

func Test_readUserInput(t *testing.T){
	doneChan := make(chan bool)

	var stdin bytes.Buffer

	stdin.Write([]byte("1\nq\n"))
	go readUserInput(&stdin, doneChan)
	<-doneChan
	close(doneChan)
}
