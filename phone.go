package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/nyaruka/phonenumbers"
)

func readCsv(inputFile string) ([][]string, error) {
	var csvFile [][]string

	file, err := os.Open(inputFile)
	if err != nil {
		return nil, fmt.Errorf("Error opening file: %w", err)
	}
	defer file.Close()

	
	reader := csv.NewReader(file)

	for {
		line, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Printf("Skipping malformed line: %s", err)
			continue
		}
		csvFile = append(csvFile, line)
	}

	if len(csvFile) == 0 {
		return nil, errors.New("Error: The CSV FILE IS EMPTY! WHERE IS THE DATA?!")
	}
	return csvFile, nil
}

func addNmberData(csvFile [][]string, col int) ([][]string, error) {
	for rowIdx := range csvFile {

		if col >= len(csvFile[rowIdx]) {
			return nil, errors.New("Error: column index out of range")
		}

		// Skip header row, handled separately below 
		// Moving it below the previous if condition to handle the case where the col is outta range the header 
		// (got runtime error when it was before the if )
		if rowIdx == 0 {

			continue
		}


		phone, err := phonenumbers.Parse(csvFile[rowIdx][col], "")

		// rowSplit1 shares the underlying array with csvFile[rowIdx] and itssafe to append to
		// because rowSplit2 is an independent copy, no aliasing issue or same pointer issue
		rowSplit1 := csvFile[rowIdx][:col+1]

		// rowSplit2 := csvFile[rowIdx][col+1:]
		// make + copy to avoid slice aliasing as appending behavior of copy or creating isnt determined 
		// overwrite rowSplit2's memory since they share the same backing array
		rowSplit2 := make([]string, len(csvFile[rowIdx][col+1:]))
		copy(rowSplit2, csvFile[rowIdx][col+1:])

		// // testing split
		// if rowIdx == 3 {

		// 	fmt.Println(rowSplit1)
		// 	fmt.Println(rowSplit2)
		// }


		if err != nil {
			// Mark unparseable numbers explicitly rather than silently dropping them
			rowSplit1 = append(rowSplit1, "INVALID NUMBER")
			rowSplit1 = append(rowSplit1, "INVALID NUMBER")
			continue
		}

		rowSplit1 = append(rowSplit1, phonenumbers.GetRegionCodeForNumber(phone))
		rowSplit1 = append(rowSplit1, numberTypeMapping[phonenumbers.GetNumberType(phone)])

		csvFile[rowIdx] = append(rowSplit1, rowSplit2...)
	}

	return csvFile, nil
}

func updateHeader(csvFile [][]string, col int) [][]string {
	// Adding the new col header names for readability AND to allow the output file to be used as input for sequential exec
	// E.g ./ctcsv 115777_calls_export_0.csv 11 ; ./ctcsv 115777_calls_export_0_NEW.csv 16
	firstRowSplit1 := csvFile[0][:col+1]

	// same make + copy pattern as data rows to avoid aliasing on the header
	firstRowSplit2 := make([]string, len(csvFile[0][col+1:]))
	copy(firstRowSplit2, csvFile[0][col+1:])


	firstRowSplit1 = append(firstRowSplit1, csvFile[0][col]+"_COUNTRY")
	firstRowSplit1 = append(firstRowSplit1, csvFile[0][col]+"_TYPE")
	
	csvFile[0] = append(firstRowSplit1, firstRowSplit2...)

	return csvFile
}

func writeCsv(csvFile [][]string, inputFile string) error {
	outputPath := strings.TrimSuffix(filepath.Base(inputFile), ".csv") + "_NEW.csv"

	outputFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("Error creating output file: %w", err)
	}
	defer outputFile.Close()


	writer := csv.NewWriter(outputFile)
	if err = writer.WriteAll(csvFile); err != nil {
		return fmt.Errorf("Error writing output file: %w", err)
	}

	return nil
}