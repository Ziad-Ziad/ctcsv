package main

import (
	"errors"
	"io"
	"strings"
	"testing"
)


func TestReadCsv(t *testing.T) {

	cases := []struct{
		input io.Reader
		expectedData [][]string
		expectedError error
	}{
		{
			input: strings.NewReader("cdrid,date,number,direction\n9499393,3/3/2002,+420773912844,outbound"),
			expectedData: [][]string{
				{"cdrid","date","number","direction"},
				{"9499393","3/3/2002","+420773912844","outbound"},
			},
			expectedError: nil,
		},
		{
			input: strings.NewReader("cdrid,date,number,direction"),
			expectedData: [][]string{
				{"cdrid","date","number","direction"},
			},
			expectedError: nil,
		},
		{
			input: strings.NewReader(""),
			expectedData: [][]string{},
			expectedError: errors.New("Error: file contains no data"),
		},
	}


	for _,c := range cases {
		actual, err := readCsv(c.input)

		if c.expectedError != nil && err == nil {
			t.Errorf("expected error %v", c.expectedError)
		} else if c.expectedError == nil && err != nil {
			t.Errorf("Expected no error, got %v", err)
		} else if c.expectedError != nil && err != nil && c.expectedError.Error() != err.Error() {
			t.Error("Errors do NOT match")
		}

		// Adding it mainly to account for any case when the expected data is nil but the actual data is not nil
		if len(c.expectedData) != len(actual) {
			t.Errorf("Row count mismatch. Expected: %v Got: %v", len(c.expectedData), len(actual))
		}

		for i := range c.expectedData{

			if len(c.expectedData[i]) != len(actual[i]) {
				t.Errorf("Column count mismatch. Expected: %v Got: %v", len(c.expectedData[i]), len(actual[i]))
			}
			for x := range c.expectedData[i] {
				if actual[i][x] != c.expectedData[i][x] {
					t.Errorf("Not Matched %v != %v", actual[i][x], c.expectedData[i][x])
				}
			}
		}
	}
}


func TestAddNumberData(t *testing.T) {

	cases := []struct{
		input [][]string
		expectedData [][]string
		expectedError error
		colIdx int
	} {
		{
			input: [][]string{
				{"cdrid","date","number","direction"}, 
				{"9499393","3/3/2002","+420773912844","outbound"},
			},

			expectedData: [][]string{
				{"cdrid","date","number","direction"}, 
				{"9499393","3/3/2002","+420773912844","CZ","MOBILE","outbound"},	
			},
			expectedError: nil,
			colIdx: 2,
		},
		{
			input: [][]string{
				{"cdrid","date","number","direction"},
			},

			expectedData: [][]string{
				{"cdrid","date","number","direction"}, 	
			},
			expectedError: nil,
			colIdx: 2,
		},
		{
			input: [][]string{
				{"cdrid","date","number","direction"}, 
				{"9499393","3/3/2002","+420773912844","outbound"},
			},

			expectedData: [][]string{
				{"cdrid","date","number","direction"}, 
				{"9499393","3/3/2002","INVALID NUMBER","INVALID NUMBER","+420773912844","outbound"},	
			},
			expectedError: nil,
			colIdx: 1,
		},
		{
			input: [][]string{
				{"cdrid","date","number","direction"}, 
				{"9499393","3/3/2002","+420773912844","outbound"},
			},

			expectedData: [][]string{},
			expectedError: errors.New("Error: column index out of range"),
			colIdx: 10,
		},
	}


	for _, c := range cases {
		actual, err := addNumberData(c.input, c.colIdx)

		if c.expectedError != nil && err == nil {
			t.Errorf("Exptected an error %v", c.expectedError)
		} else if c.expectedError == nil && err != nil {
			t.Errorf("Exptected no error, got %v", err)
		} else if c.expectedError != nil && err != nil &&  c.expectedError.Error() != err.Error() {
			t.Errorf("Exptected error %v, got %v", c.expectedError, err)
		}

		if len(c.expectedData) != len(actual) {
			t.Errorf("Row count mismatch. Expected: %v Got: %v", len(c.expectedData), len(actual))
		}


		for i := range c.expectedData {

			if len(c.expectedData[i]) != len(actual[i]) {
				t.Errorf("Column count mismatch. Expected: %v Got: %v", len(c.expectedData[i]), len(actual[i]))
			}

			for x := range c.expectedData[i] {
				if c.expectedData[i][x] != actual[i][x] {
					t.Errorf("Output do not match Expected: %v Got: %v", c.expectedData[i][x], actual[i][x])
				}
			}
		}

	}

} 


func TestUpdateHeader(t *testing.T) {

	cases := []struct{
		input [][]string
		expectedData [][]string
		expectedError error
		colIdx int
	} {
		{
			input: [][]string{
				{"cdrid","date","number","direction"}, 
			},

			expectedData: [][]string{
				{"cdrid","date","number","number_COUNTRY","number_TYPE","direction"}, 	
			},
			colIdx: 2,
		},
		{
			input: [][]string{
				{"cdrid","date","number","direction"}, 
			},

			expectedData: [][]string{
				{"cdrid","date","date_COUNTRY","date_TYPE","number","direction"}, 
			},
			colIdx: 1,
		},
	}


	for _, c := range cases {
		actual := updateHeader(c.input, c.colIdx)

		if len(c.expectedData) != len(actual) {
			t.Errorf("Row count mismatch. Expected: %v Got: %v", len(c.expectedData), len(actual))
		}

		for i := range c.expectedData {

			if len(c.expectedData[i]) != len(actual[i]) {
				t.Errorf("Column count mismatch. Expected: %v Got: %v", len(c.expectedData[i]), len(actual[i]))
			}

			for x := range c.expectedData[i] {
				if c.expectedData[i][x] != actual[i][x] {
					t.Errorf("Output do not match. Exptected: %v, Got: %v", c.expectedData[i][x], actual[i][x])
				}
			}
		}
	}

}