package repl

import (
	"testing"
	"strings"
)

func TestCleanInput(t *testing.T){
type test struct {
	input string
	expected [] string
}

	cases := []test {
		{input: "  hello  world  ",
		expected: []string {"hello", "world"},
	}}
	for _, c := range cases {
		actual := CleanInput(c.input)
		if len(c.expected) != len(actual) {
			t.Errorf("Input string not splitting properly. Expected %v Received %v", c.expected, actual)
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("Split property mismatch. Expected %v Recieved %v", expectedWord, actual)
			}
		}
	}
}

func TestHelpExecute(t *testing.T) {
	r := NewRepl();
	cmd := HelpCommand{}

	output, err := cmd.Execute(r)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)

	}
	if !strings.Contains(output, "help") {
		t.Fatalf("expected help in output, got %q", output)
	}

}

func TestExitExecute(t *testing.T) {
	r := NewRepl();
	cmd := HelpCommand{}

	output, err := cmd.Execute(r)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)

	}
	if !strings.Contains(output, "exit") {
		t.Fatalf("expected exit in output, got %q", output)
	}

}

//TODO finish the rest of the command tests. Too tired