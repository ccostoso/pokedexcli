package main

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ccostoso/pokedexcli/internal/pokeapi"
	"github.com/ccostoso/pokedexcli/internal/pokecache"
)

func TestCommandMap(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{
			input:    "mapb",
			expected: "No previous page available.",
		},
		{
			input: "map",
			expected: `1: canalave-city-area
2: eterna-city-area
3: pastoria-city-area
4: sunyshore-city-area
5: sinnoh-pokemon-league-area
6: oreburgh-mine-1f
7: oreburgh-mine-b1f
8: valley-windworks-area
9: eterna-forest-area
10: fuego-ironworks-area
11: mt-coronet-1f-route-207
12: mt-coronet-2f
13: mt-coronet-3f
14: mt-coronet-exterior-snowfall
15: mt-coronet-exterior-blizzard
16: mt-coronet-4f
17: mt-coronet-4f-small-room
18: mt-coronet-5f
19: mt-coronet-6f
20: mt-coronet-1f-from-exterior`,
		}, {
			input: "map",
			expected: `1: mt-coronet-1f-route-216
2: mt-coronet-1f-route-211
3: mt-coronet-b1f
4: great-marsh-area-1
5: great-marsh-area-2
6: great-marsh-area-3
7: great-marsh-area-4
8: great-marsh-area-5
9: great-marsh-area-6
10: solaceon-ruins-2f
11: solaceon-ruins-1f
12: solaceon-ruins-b1f-a
13: solaceon-ruins-b1f-b
14: solaceon-ruins-b1f-c
15: solaceon-ruins-b2f-a
16: solaceon-ruins-b2f-b
17: solaceon-ruins-b2f-c
18: solaceon-ruins-b3f-a
19: solaceon-ruins-b3f-b
20: solaceon-ruins-b3f-c`,
		},
		{
			input: "mapb",
			expected: `1: canalave-city-area
2: eterna-city-area
3: pastoria-city-area
4: sunyshore-city-area
5: sinnoh-pokemon-league-area
6: oreburgh-mine-1f
7: oreburgh-mine-b1f
8: valley-windworks-area
9: eterna-forest-area
10: fuego-ironworks-area
11: mt-coronet-1f-route-207
12: mt-coronet-2f
13: mt-coronet-3f
14: mt-coronet-exterior-snowfall
15: mt-coronet-exterior-blizzard
16: mt-coronet-4f
17: mt-coronet-4f-small-room
18: mt-coronet-5f
19: mt-coronet-6f
20: mt-coronet-1f-from-exterior`,
		},
	}

	// Shared across cases so pagination state (next/previous URLs) carries over between calls
	cfg := &config{
		commands:      getCommands(),
		pokeapiClient: pokeapi.NewClient(5 * time.Second),
		pokecache:     pokecache.NewCache(5 * time.Minute),
	}

	for _, c := range cases {
		output := captureStdout(t, func() {
			var err error
			switch c.input {
			case "map":
				err = commandMap(cfg)
			case "mapb":
				err = commandMapb(cfg)
			default:
				t.Fatalf("unrecognized command %q", c.input)
			}
			if err != nil {
				t.Errorf("%s returned error: %v", c.input, err)
			}
		})

		actual := strings.TrimRight(output, "\n")
		if actual != c.expected {
			t.Errorf("%s output = %q; want %q", c.input, actual, c.expected)
		}
	}
}

// captureStdout redirects os.Stdout for the duration of fn and returns what was written to it
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	// Create a pipe to capture stdout
	// r is the read end, w is the write end
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("failed to create pipe: %v", err)
	}

	// Redirect os.Stdout to the write end of the pipe
	origStdout := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = origStdout }()

	fn()

	w.Close()
	var buf bytes.Buffer
	io.Copy(&buf, r)
	return buf.String()
}
