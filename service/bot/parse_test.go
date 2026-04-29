package bot

import (
	"fmt"
	"testing"
)

func TestParserFuzz(t *testing.T) {
	called := false
	command := Command{
		Name:        "test",
		Description: "Test",
		Args:        []Argument{{Name: "arg", Field: "field"}},
		Execute: func([]string) (ResponseData, error) {
			called = true

			return ResponseData{Message:""}, nil
		},
	}

	parser := Parser{Commands: []Command{command}}
	messageObject, err := parser.Parse("test")
	message := messageObject.Message
	
	if err != nil {
		t.Errorf("Failed to parse 'test': %v", err)
	}

	if message != "" {
		t.Errorf("Failed to create message!")
	}

	if !called {
		t.Errorf("Expected test command to be called but was: %v", called)
	}

	messageObject, err = parser.Parse("fizz")
	message = messageObject.Message
	
	if err != nil {
		t.Errorf("Failed to parse 'test': %v", err)
	}

	if message != "" {
		t.Errorf("Failed to create message!")
	}

	messageObject, err = parser.Parse("fizz")
	message = messageObject.Message
	if err != nil {
		t.Errorf("Failed to parse 'test': %v", err)
	}

	if message != "" {
		t.Errorf("Failed to create message!")
	}

}

func TestParserError(t *testing.T) {
	command := Command{
		Name:        "test",
		Description: "Test",
		Args:        []Argument{{Name: "arg", Field: "field"}},
		Execute: func([]string) (ResponseData, error) {
			return ResponseData{Message: ""}, fmt.Errorf("New Error")
		},
	}

	parser := Parser{Commands: []Command{command}}
	
	messageObject, err := parser.Parse("test")
	msg := messageObject.Message
	
	if err == nil {
		t.Errorf("Expected Error to be assigned from command execution.")
	}

	if msg != "" {
		t.Errorf("Message set to: %v", msg)
	}
}

func TestParserEmpty(t *testing.T) {
	parser := Parser{}
	messageObject, err := parser.Parse("test")
	msg := messageObject.Message
	
	if err != nil {
		t.Errorf("Expected Error to be unassigned from parser: %v.", err)
	}

	if msg != "" {
		t.Errorf("Message set to: %v", msg)
	}
}
