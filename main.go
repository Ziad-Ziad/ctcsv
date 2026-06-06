package main

import (
    "os"
    "fmt"
    "errors"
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

func main() {
	// !! in v2 use streaming for each row: read, modify and write. !!
	// !! in v2 allow multiple cols as args, processing can be sequential like ./ctcsv x then ./ctcsv x_NEW within the code or a func that does both
	// maybe implementing the previous point concurrently but it will introduce complexity and race conditions

	// Args 
	args := os.Args
	if len(args) < 3 {
		log.Fatal("Usage: ./ctcsv <file.csv> <col_index>")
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
	col--

	// Read csv
	csvFile, err := readCsv(inputFile)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	// Modify rows 
	csvFile, err = addNmberData(csvFile, col)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}


	// Update headers
	csvFile = updateHeader(csvFile, col)

	// outputFile := args[1][:len(args[1])-4]

	// Write output and the output is always written to the working dir
	err = writeCsv(csvFile, inputFile)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

    // fmt.Println(outputPath)
	fmt.Println("Done")
}