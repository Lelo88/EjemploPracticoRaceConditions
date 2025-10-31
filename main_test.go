package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

func Test_main(t *testing.T) {
	// Given
	stdout := os.Stdout
	
	read, write, err := os.Pipe()
	if err != nil {
		t.Fatalf("Failed to create pipe: %v", err)
	}
	os.Stdout = write
	defer func() { os.Stdout = stdout }()

	main()
	write.Close()
	result, err := io.ReadAll(read)
	if err != nil {
		t.Fatalf("Failed to read from pipe: %v", err)
	}
	output := string(result)

	os.Stdout = stdout

	// Then 
	if !strings.Contains(output, "Initial account balance: $0.00") {
		t.Errorf("Expected initial balance output not found")
	}
}