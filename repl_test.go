package main

import ("testing")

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
		actual := cleanInput(c.input)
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