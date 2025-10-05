// Version 1:
// Parsing movies into memory and testing

package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Movie row represented as a structure
type Movie struct {
	ID        string
	Title     string   // title
	Year      int      // year
	Minutes   int      // minutes
	Genres    []string // genre (comma separated list)
	Directors []string // director (can be one or many, comma separated)
	Countries []string // country (comma separated)
}

//-----------------------------------------------------
// Helper Functions:
//-----------------------------------------------------

// getValue safely extracts a column's value from a CSV row,
// given its header map and column name.
// If the column name doesn't exist, it returns an empty string.
func getValue(row []string, header map[string]int, name string) string {
	i, ok := header[strings.ToLower(name)]
	if !ok || i >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[i])
}

// toInt converts a string to an integer.
// If conversion fails, it returns 0
func toInt(s string) int {
	if s == "" {
		return 0
	}
	n, _ := strconv.Atoi(s)
	return n
}

// splitCommaList splits a comma-separated string like
// "Action, Adventure, Sci-Fi" into a slice []string{"Action", "Adventure", "Sci-Fi"}.
// If the input string is empty, it returns nil.
func splitCommaList(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// -------------------------------------------------
// LOAD FUNCTION
// -------------------------------------------------

// loadMovies reads movies.csv and stores each row
// in a map where the key is the movie ID (string),
// and the value is a Movie struct pointer.
// loadMovies reads movies.csv and puts rows into a map by movie ID.

func loadMovies(path string) (map[string]*Movie, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1 // allow flexible column counts

	rows, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	if len(rows) == 0 {
		return nil, fmt.Errorf("empty csv: %s", path)
	}

	// Build header map: column name → index
	header := map[string]int{}
	for i, h := range rows[0] {
		header[strings.ToLower(strings.TrimSpace(h))] = i
	}

	movies := map[string]*Movie{}

	for i := 1; i < len(rows); i++ {
		row := rows[i]
		id := getValue(row, header, "id")
		if id == "" {
			continue
		}

		m := &Movie{
			ID:        id,
			Title:     getValue(row, header, "title"),
			Year:      toInt(getValue(row, header, "year")),
			Minutes:   toInt(getValue(row, header, "minutes")),
			Genres:    splitCommaList(getValue(row, header, "genre")),
			Directors: splitCommaList(getValue(row, header, "director")),
			Countries: splitCommaList(getValue(row, header, "country")),
		}
		movies[id] = m
	}

	return movies, nil
}

// ----------------------------------------------
// MAIN FUNCTION
// ----------------------------------------------

func main() {

	movieFile := "movies.csv"

	// Load movies.csv
	movies, err := loadMovies(movieFile)
	if err != nil {
		fmt.Println("Error loading movies:", err)
		return
	}
	fmt.Println("File Loaded.")

	count := 0
	for _, m := range movies {
		fmt.Printf("- %s (%d) — %d minutes\n", m.Title, m.Year, m.Minutes)
		count++
		if count == 3 {
			break
		}
	}
}
