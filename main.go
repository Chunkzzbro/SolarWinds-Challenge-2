// Version 0:
// Checks if movies.csv and ratings.csv exist in the directory and prints out the headers and a sample row to learn the structure

package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
)

func main() {

	// Csv files provided to u
	csv_files := []string{"movies.csv", "ratings.csv"}

	for _, filename := range csv_files {

		fmt.Println("Checking file: ", filename)

		file, err := os.Open(filename)
		if err != nil {
			fmt.Println("File couldnt be opened", err)
			continue
		}

		reader := csv.NewReader(file)

		// Read all lines from the CSV
		rows, err := reader.ReadAll()
		if err != nil {
			fmt.Println("Error faced while reading file", err)
			continue
		}

		header := rows[0]
		fmt.Println("Structure of the csv file ", filename, ": ")
		fmt.Println("Number of rows:", len(rows)-1)
		fmt.Println("Column names:", strings.Join(header, ", "))

		// Printing out a sample row
		fmt.Println("\nSample rows:")
		fmt.Println(strings.Join(rows[1], ", "))
		fmt.Println()

		defer file.Close()
	}
}
