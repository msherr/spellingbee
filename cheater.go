/**

A solver of NYTimes Spelling Bees

Micah Sherr <msherr@cs.georgetown.edu>
*/

package main

import (
	"fmt"
	"io/ioutil"
	"os"
	"sort"
	"strings"

	"github.com/akamensky/argparse"
	"github.com/fatih/color"

	"spellingbee/rules"
)

const DEFAULT_DICTFILE string = "/usr/share/dict/words"

// parseWords splits a dictionary into lines and keeps the lower-case words.
// It accepts both Unix and Windows line endings.
func parseWords(dictionary string) []string {
	words := make([]string, 0)
	for _, candidate := range strings.Split(dictionary, "\n") {
		candidate = strings.TrimSuffix(candidate, "\r")
		if candidate == strings.ToLower(candidate) {
			words = append(words, candidate)
		}
	}
	return words
}

// solve returns the words that solve the puzzle, with those that use every
// letter kept separate. The puzzle must satisfy rules.IsPuzzle.
func solve(puzzle string, words []string) (winners, pangrams []string) {
	for _, word := range words {
		if !rules.IsValid(puzzle, word) {
			continue
		}
		if rules.UsesAll(puzzle, word) {
			pangrams = append(pangrams, word)
		} else {
			winners = append(winners, word)
		}
	}
	sortWords(winners)
	sortWords(pangrams)
	return winners, pangrams
}

// sortWords sorts by length, then alphabetically.
func sortWords(words []string) {
	sort.Slice(words, func(i, j int) bool {
		if len(words[i]) != len(words[j]) {
			return len(words[i]) < len(words[j])
		}
		return words[i] < words[j]
	})
}

func main() {
	parser := argparse.NewParser("spellingbee", "solves NYTimes spelling bees")
	dictfile := parser.String("d", "dict", &argparse.Options{
		Default: DEFAULT_DICTFILE,
		Help:    "path to dictionary file",
	})
	puzzle := parser.String("p", "puzzle", &argparse.Options{
		Required: true,
		Help:     "puzzle letters (put center letter first)",
	})
	quietmode := parser.Flag("q", "quiet", &argparse.Options{
		Help: "quiet mode; only output words",
	})

	err := parser.Parse(os.Args)
	if err != nil {
		fmt.Print(parser.Usage(err))
		panic("invalid usage")
	}

	if !*quietmode {
		fmt.Print("Spelling bee cheater!  Shame on you.\n\n\n")
	}

	*puzzle = strings.ToLower(*puzzle)
	if !rules.IsPuzzle(*puzzle) {
		fmt.Fprintln(os.Stderr, "invalid puzzle: use only the letters a-z, center letter first")
		os.Exit(2)
	}

	// read dictionary; consider only lower-case words
	dat, err := ioutil.ReadFile(*dictfile)
	if err != nil {
		panic("cannot open dictionary file")
	}
	winners, solutions := solve(*puzzle, parseWords(string(dat)))

	// print winners
	for _, winner := range winners {
		fmt.Println(winner)
	}
	blueBold := color.New(color.FgBlue, color.Bold)
	for _, solution := range solutions {
		blueBold.Println(solution)
	}

	if !*quietmode {
		fmt.Printf("\n\nFound %d words.\n", len(winners)+len(solutions))
	}

}
