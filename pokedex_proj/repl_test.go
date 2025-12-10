package main

import ("testing"
	"time"
	"github.com/evok02/pokedex/internal/pokecache"
	"github.com/evok02/pokedex/input"
	"fmt"
)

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
func TestAddGet(t *testing.T) {
	const interval = 5 * time.Second
	cases := []struct {
		key string
		val []byte
	}{
		{
			key: "https://example.com",
			val: []byte("testdata"),
		},
		{
			key: "https://example.com/path",
			val: []byte("moretestdata"),
		},
	}

	for i, c := range cases {
		t.Run(fmt.Sprintf("Test case %v", i), func(t *testing.T) {
			cache := pokecache.NewCache(interval)
			cache.Add(c.key, c.val)
			val, ok := cache.Get(c.key)
			if !ok {
				t.Errorf("expected to find key")
				return
			}
			if string(val) != string(c.val) {
				t.Errorf("expected to find value")
				return
			}
		})
	}
}

func TestReapLoop(t *testing.T) {
	const baseTime = 5 * time.Millisecond
	const waitTime = baseTime + 5*time.Millisecond
	cache := pokecache.NewCache(baseTime)
	cache.Add("https://example.com", []byte("testdata"))

	_, ok := cache.Get("https://example.com")
	if !ok {
		t.Errorf("expected to find key")
		return
	}

	time.Sleep(waitTime)

	_, ok = cache.Get("https://example.com")
	if ok {
		t.Errorf("expected to not find key")
		return
	}
}
