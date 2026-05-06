package search

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/gitstq/shellforge/internal/parser"
)

// SearchResult represents a search match
type SearchResult struct {
	Name        string
	Description string
	Score       float64
	Group       string
	Tags        []string
	Aliases     []string
}

// FuzzySearch performs fuzzy matching on commands
func FuzzySearch(commands map[string]*parser.Command, query string) []SearchResult {
	if query == "" {
		return listAll(commands)
	}

	query = strings.ToLower(query)
	var results []SearchResult

	for name, cmd := range commands {
		score := calculateScore(name, cmd, query)
		if score > 0 {
			results = append(results, SearchResult{
				Name:        name,
				Description: cmd.Description,
				Score:       score,
				Group:       cmd.Group,
				Tags:        cmd.Tags,
				Aliases:     cmd.Aliases,
			})
		}

		// Also search subcommands
		for subName, subCmd := range cmd.Subcommands {
			fullName := name + " " + subName
			score := calculateScore(fullName, subCmd, query)
			if score > 0 {
				results = append(results, SearchResult{
					Name:        fullName,
					Description: subCmd.Description,
					Score:       score,
					Group:       cmd.Group,
					Tags:        append(cmd.Tags, subCmd.Tags...),
					Aliases:     subCmd.Aliases,
				})
			}
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	return results
}

func calculateScore(name string, cmd *parser.Command, query string) float64 {
	var score float64
	nameLower := strings.ToLower(name)
	descLower := strings.ToLower(cmd.Description)

	// Exact name match (highest priority)
	if nameLower == query {
		return 100
	}

	// Name starts with query
	if strings.HasPrefix(nameLower, query) {
		score += 80
	}

	// Name contains query
	if strings.Contains(nameLower, query) {
		score += 60
	}

	// Alias match
	for _, alias := range cmd.Aliases {
		aliasLower := strings.ToLower(alias)
		if aliasLower == query {
			score += 90
		} else if strings.HasPrefix(aliasLower, query) {
			score += 70
		} else if strings.Contains(aliasLower, query) {
			score += 50
		}
	}

	// Description contains query
	if strings.Contains(descLower, query) {
		score += 40
	}

	// Tag match
	for _, tag := range cmd.Tags {
		if strings.ToLower(tag) == query {
			score += 30
		}
	}

	// Group match
	if strings.ToLower(cmd.Group) == query {
		score += 25
	}

	// Fuzzy character matching (subsequence)
	score += fuzzyMatch(nameLower, query) * 20

	return score
}

// fuzzyMatch calculates a subsequence match score
func fuzzyMatch(text, query string) float64 {
	if len(query) == 0 {
		return 1.0
	}

	textIdx := 0
	queryIdx := 0
	lastMatchDist := 0.0
	consecutive := 0

	for textIdx < len(text) && queryIdx < len(query) {
		if text[textIdx] == query[queryIdx] {
			if textIdx > 0 && queryIdx > 0 && text[textIdx-1] == query[queryIdx-1] {
				consecutive++
			} else {
				consecutive = 1
			}
			lastMatchDist += float64(consecutive)
			queryIdx++
		}
		textIdx++
	}

	if queryIdx != len(query) {
		return 0
	}

	// Normalize score
	maxDist := float64(len(query) * (len(query) + 1) / 2)
	return lastMatchDist / maxDist
}

func listAll(commands map[string]*parser.Command) []SearchResult {
	var results []SearchResult
	for name, cmd := range commands {
		results = append(results, SearchResult{
			Name:        name,
			Description: cmd.Description,
			Score:       1,
			Group:       cmd.Group,
			Tags:        cmd.Tags,
			Aliases:     cmd.Aliases,
		})
		for subName, subCmd := range cmd.Subcommands {
			results = append(results, SearchResult{
				Name:        name + " " + subName,
				Description: subCmd.Description,
				Score:       1,
				Group:       cmd.Group,
				Tags:        append(cmd.Tags, subCmd.Tags...),
			})
		}
	}
	sort.Slice(results, func(i, j int) bool {
		return results[i].Name < results[j].Name
	})
	return results
}

// PrintResults prints search results in a formatted table
func PrintResults(results []SearchResult, verbose bool) {
	if len(results) == 0 {
		fmt.Println("No matching commands found.")
		return
	}

	maxNameLen := 0
	for _, r := range results {
		l := len(r.Name)
		if l > maxNameLen {
			maxNameLen = l
		}
	}
	maxNameLen = int(math.Min(float64(maxNameLen+2), 40))

	for _, r := range results {
		nameStr := fmt.Sprintf("%-*s", maxNameLen, r.Name)
		descStr := r.Description
		if len(descStr) > 60 {
			descStr = descStr[:57] + "..."
		}

		fmt.Printf("  \033[32m%s\033[0m  %s\n", nameStr, descStr)

		if verbose {
			if len(r.Tags) > 0 {
				fmt.Printf("  %s  \033[90mtags: %s\033[0m\n", strings.Repeat(" ", maxNameLen), strings.Join(r.Tags, ", "))
			}
			if len(r.Aliases) > 0 {
				fmt.Printf("  %s  \033[90maliases: %s\033[0m\n", strings.Repeat(" ", maxNameLen), strings.Join(r.Aliases, ", "))
			}
			if r.Group != "" {
				fmt.Printf("  %s  \033[90mgroup: %s\033[0m\n", strings.Repeat(" ", maxNameLen), r.Group)
			}
		}
	}

	fmt.Printf("\n  \033[90mFound %d command(s)\033[0m\n", len(results))
}
