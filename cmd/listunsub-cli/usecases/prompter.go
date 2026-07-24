package usecases

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// Prompter defines the interface for interactive user confirmation.
type Prompter interface {
	// Confirm asks the user a yes/no question and returns true for yes, false for no.
	Confirm(message string) (bool, error)
}

// StdinPrompter implements Prompter using standard input.
type StdinPrompter struct {
	reader *bufio.Reader
}

// NewStdinPrompter creates a new StdinPrompter reading from os.Stdin.
func NewStdinPrompter() *StdinPrompter {
	return &StdinPrompter{reader: bufio.NewReader(os.Stdin)}
}

// NewPrompterWithReader creates a StdinPrompter reading from the provided reader.
// Useful for testing with simulated input.
func NewPrompterWithReader(r io.Reader) *StdinPrompter {
	return &StdinPrompter{reader: bufio.NewReader(r)}
}

// Confirm prompts the user with the given message and reads a single line of input.
// Returns true for "y" or "Y", false for "n" or "N". Returns error for empty input.
func (p *StdinPrompter) Confirm(message string) (bool, error) {
	fmt.Print(message)
	input, err := p.reader.ReadString('\n')
	if err != nil {
		return false, fmt.Errorf("usecases: failed to read input: %w", err)
	}

	input = strings.TrimSpace(input)
	switch strings.ToLower(input) {
	case "y", "yes":
		return true, nil
	case "n", "no":
		return false, nil
	default:
		return false, fmt.Errorf("usecases: invalid input %q, expected y/n", input)
	}
}
