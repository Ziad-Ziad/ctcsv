package main

import (
    "os"
    "fmt"
    // "errors"
    "encoding/csv"
    "log"
    "io"
    "strconv"
    "github.com/nyaruka/phonenumbers"
    "path/filepath"
    "strings"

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
func main() {
	// !! in v2 use streaming for each row: read, modify and write. !!
	// !! in v2 allow multiple cols as args, processing can be sequential like ./ctcsv x then ./ctcsv x_NEW within the code or a func that does both
	// maybe implementing the previous point concurrently but it will introduce complexity and race conditions

	// Args 
	args := os.Args
	if len(args) < 3 {
		log.Fatal("Usage: ctcsv <file.csv> <col_index>")
	}

	inputFile := args[1]

	// Only accept .csv files since output naming depends on the extension
	if !strings.HasSuffix(inputFile, ".csv") {
		log.Fatal("Error: input file must have a .csv extension")
	}

	col, err := strconv.Atoi(args[2])
	if err != nil {
		log.Fatal("Error: second argument is not a valid column index")
	}

	// Read csv
	file, err := os.Open(inputFile)
	if err != nil {
		log.Fatal("Error opening file:", err)
	}
	defer file.Close()

	var csvFile [][]string
	reader := csv.NewReader(file)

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

	// Modify rows 
	for rowIdx := range csvFile {
		// Skip header row — handled separately below
		if rowIdx == 0 {
			continue
		}

		if col >= len(csvFile[rowIdx]) {
			log.Fatal("Error: column index out of range")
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

		// testing split
		if rowIdx == 3 {

			fmt.Println(rowSplit1)
			fmt.Println(rowSplit2)
		}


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

	// Adding the new col header names for readability AND to allow the output file to be used as input for sequential exec
	// E.g ./ctcsv 115777_calls_export_0.csv 11 ; ./ctcsv 115777_calls_export_0_NEW.csv 16
	firstRowSplit1 := csvFile[0][:col+1]
	firstRowSplit2 := make([]string, len(csvFile[0][col+1:]))
	copy(firstRowSplit2, csvFile[0][col+1:])


	firstRowSplit1 = append(firstRowSplit1, csvFile[0][col]+"_COUNTRY")
	firstRowSplit1 = append(firstRowSplit1, csvFile[0][col]+"_TYPE")
	
	csvFile[0] = append(firstRowSplit1, firstRowSplit2...)

	// outputFile := args[1][:len(args[1])-4]

	// Write output and the output is always written to the working dir
	outputPath := strings.TrimSuffix(filepath.Base(inputFile), ".csv") + "_NEW.csv"

	outputFile, err := os.Create(outputPath)
	if err != nil {
		log.Fatal("Error creating output file:", err)
	}
	defer outputFile.Close()

	writer := csv.NewWriter(outputFile)
	if err = writer.WriteAll(csvFile); err != nil {
		log.Fatal("Error writing output file:", err)
	}

    // fmt.Println(outputPath)
	fmt.Println("Done")
}