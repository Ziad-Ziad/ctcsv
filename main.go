package main

import (
    "os"
    "fmt"
    "log"
    "strconv"
    "github.com/nyaruka/phonenumbers"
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
	if len(args) != 3 {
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

	// anyone using the program would expect the col to start from 1 not 0
	col--

	file, err := os.Open(inputFile)
	if err != nil {
		log.Fatal("Error opening file: ", err)
	}
	defer file.Close()

	// Read csv
	csvFile, err := readCsv(file)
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

	fmt.Println("Done")
}