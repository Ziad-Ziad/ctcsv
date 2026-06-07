package main

import (
	"encoding/csv"
	"errors"
	"log"
	"io"
	"os"
	"path/filepath"
	"strings"
	"fmt"

	"github.com/nyaruka/phonenumbers"
)



// map the nyaruka/phonenumbers PhoneNumberType iota constants to strings 
var numberTypeMapping = map[phonenumbers.PhoneNumberType]string{
    phonenumbers.FIXED_LINE: "FIXED_LINE",
    phonenumbers.MOBILE: "MOBILE",
    phonenumbers.FIXED_LINE_OR_MOBILE: "FIXED_LINE_OR_MOBILE",
    phonenumbers.TOLL_FREE: "TOLL_FREE",
    phonenumbers.PREMIUM_RATE: "PREMIUM_RATE",
    phonenumbers.SHARED_COST: "SHARED_COST",
    phonenumbers.VOIP: "VOIP",
    phonenumbers.PERSONAL_NUMBER: "PERSONAL_NUMBER",
    phonenumbers.PAGER: "PAGER",
    phonenumbers.UAN: "UAN",
    phonenumbers.VOICEMAIL: "VOICEMAIL",
    phonenumbers.UNKNOWN: "UNKNOWN",
}

func readCsv(file io.Reader) ([][]string, error) {
	var csvFile [][]string
	
	reader := csv.NewReader(file)

	// Used .Read() instead of ReadAll() to print in case the row cant be parsed
	for {
		line, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Printf("Skipping malformed line: %s", err)
			continue
		}
		csvFile = append(csvFile, line)
	}

	if len(csvFile) == 0 {
		return nil, errors.New("Error: file contains no data")
	}

	return csvFile, nil
}

func addNumberData(csvFile [][]string, colIdx int) ([][]string, error) {
	for rowIdx := range csvFile {

		if colIdx >= len(csvFile[rowIdx]) {
			return nil, errors.New("Error: column index out of range")
		}

		// Skip header row, handled separately below 
		// Moving it below the previous if condition to handle the case where the colIdx is outta range the header 
		// (got runtime error when it was before the if )
		if rowIdx == 0 {
			continue
		}


		phone, err := phonenumbers.Parse(csvFile[rowIdx][colIdx], "")

		// rowSplit1 shares the underlying array with csvFile[rowIdx] and itssafe to append to
		// because rowSplit2 is an independent copy, no aliasing issue or same pointer issue
		rowSplit1 := csvFile[rowIdx][:colIdx+1]

		// rowSplit2 := csvFile[rowIdx][colIdx+1:]
		// make + copy to avoid slice aliasing as appending behavior of copy or creating isnt determined 
		// overwrite rowSplit2's memory since they share the same backing array
		rowSplit2 := make([]string, len(csvFile[rowIdx][colIdx+1:]))
		copy(rowSplit2, csvFile[rowIdx][colIdx+1:])

		if err != nil {
			// Mark unparseable numbers explicitly rather than silently dropping them
			rowSplit1 = append(rowSplit1, "INVALID NUMBER")
			rowSplit1 = append(rowSplit1, "INVALID NUMBER")
		} else {
			rowSplit1 = append(rowSplit1, phonenumbers.GetRegionCodeForNumber(phone))
			rowSplit1 = append(rowSplit1, numberTypeMapping[phonenumbers.GetNumberType(phone)])
		}

		csvFile[rowIdx] = append(rowSplit1, rowSplit2...)
	}

	return csvFile, nil
}

func updateHeader(csvFile [][]string, colIdx int) [][]string {
	// Adding the new colIdx header names for readability AND to allow the output file to be used as input for sequential exec
	// E.g ./ctcsv 115777_calls_export_0.csv 11 ; ./ctcsv 115777_calls_export_0_NEW.csv 16
	firstRowSplit1 := csvFile[0][:colIdx+1]

	// same make + copy pattern as data rows to avoid aliasing on the header
	firstRowSplit2 := make([]string, len(csvFile[0][colIdx+1:]))
	copy(firstRowSplit2, csvFile[0][colIdx+1:])


	firstRowSplit1 = append(firstRowSplit1, csvFile[0][colIdx]+"_COUNTRY")
	firstRowSplit1 = append(firstRowSplit1, csvFile[0][colIdx]+"_TYPE")
	
	csvFile[0] = append(firstRowSplit1, firstRowSplit2...)

	return csvFile
}

// writeCsv writes the new csv file that includes the phone data to a new file in the current directory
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