package main

import (
    "os"
    "fmt"
    "log"
    "strconv"
    "strings"

)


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
	colIdx := col - 1

	file, err := os.Open(inputFile)
	if err != nil {
		log.Fatal("Error opening file: ", err)
	}
	defer file.Close()

	// Read csv
	fmt.Println("Reading the file...")
	csvFile, err := readCsv(file)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	// Modify rows 
	fmt.Println("Adding the new data...")
	csvFile, err = addNumberData(csvFile, colIdx)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}


	// Update headers, adds 2 new col names number _COUNTRY and _TYPE
	csvFile = updateHeader(csvFile, colIdx)

	// outputFile := args[1][:len(args[1])-4]

	// Write output and the output is always written to the working dir
	fmt.Println("Creating the new file...")
	err = writeCsv(csvFile, inputFile)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	fmt.Println("Done!")
}