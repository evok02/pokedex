package main

import ("testing"
	"github.com/evok02/pokedex/input")
func TestCleanInput(t *testing.T) {
	cases := []struct{
		input string
		expected []string
	}{
		{
		input: "Hello World   ",
		expected: []string{"hello", "world"},
	},	{
		input: " wassup   homie  ",
		expected: []string{"wassup", "homie"},
	},	{
		input: "testing function...  ",
		expected: []string{"testing", "function..."},
	}}
	for _, c := range cases {
		actual := input.CleanInput(c.input)
		if len(actual) != len(c.expected){
			t.Errorf("Incorrect length of the result")
		}
		for i := range actual {
			word := actual[i]		
			expected := c.expected[i]
			if word != expected{
				t.Errorf("%s doesnt't match %s", word, expected)
			}
		}
	}
}
