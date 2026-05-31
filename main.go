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
	var csvFile [][]string


	args := os.Args
	inputFile := args[1]
	if len(args) < 2 {
		log.Fatal("At least 2 args should be provided")
	}

	if !strings.HasSuffix(inputFile, ".csv") {
		log.Fatal("invalid file")
	}

	file, err := os.Open(inputFile)
	if err != nil {
		log.Fatal("Error openning file:", err)

	}
	defer file.Close()

	reader := csv.NewReader(file)

	for {
		line, err := reader.Read()
		if err == io.EOF {
			break
		}

		if err != nil {
			log.Printf("Error reading the file: %s", err)
			continue
		}
		csvFile = append(csvFile, line)
	}

	col, err := strconv.Atoi(args[2])
	if err != nil {
		log.Fatal("The second arugment is not a valid column")
	}


	for rowIdx := range csvFile {
		if rowIdx == 0 {
			continue
		}

		if col >= len(csvFile[rowIdx]) {
			log.Fatal("Column index out of range")
		}
		phone, err := phonenumbers.Parse(csvFile[rowIdx][col], "")
		if err != nil {
			csvFile[rowIdx] = append(csvFile[rowIdx], "INVALID NUMBER")
			csvFile[rowIdx] = append(csvFile[rowIdx], "INVALID NUMBER")
			continue
		}
		csvFile[rowIdx] = append(csvFile[rowIdx], phonenumbers.GetRegionCodeForNumber(phone))
		csvFile[rowIdx] = append(csvFile[rowIdx], numberTypeMapping[phonenumbers.GetNumberType(phone)])
	}

	// outputFile := args[1][:len(args[1])-4]

	outputPath := filepath.Base(inputFile)
	outputPath = strings.TrimSuffix(outputPath, ".csv")+"_NEW.csv"

	outputFile, err := os.Create(outputPath)
	if err != nil {
		log.Fatal("Error creating the output file: ", err)
	}
	defer outputFile.Close()

	writer := csv.NewWriter(outputFile)
	err = writer.WriteAll(csvFile)
	if err != nil {
		log.Fatal("Error writing data to the output file: ", err)
	}

	// fmt.Println(outputPath)
	fmt.Printf("DONE \n")
}