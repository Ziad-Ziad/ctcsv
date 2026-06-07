# ctcsv

A CLI tool that adds phone number data (country and number type) to a CSV file for a given column.

## Usage

```bash
./ctcsv <file.csv> <col>
```

- `file.csv` — path to the input CSV file
- `col` — The column number

Output is written to `<filename>_NEW.csv` in the current working directory.

## Example

```bash
./ctcsv calls_export.csv 12
```

This reads column 12, parses each phone number, and appends two new columns inline after it:
- `<col_name>_COUNTRY` — ISO2 region code (e.g. `CZ`, `US`, `EG`)
- `<col_name>_TYPE` — number type (e.g. `MOBILE`, `FIXED_LINE`, `VOIP`)


## Invalid numbers

Rows with unparseable phone numbers are not dropped — they get `INVALID NUMBER` in both new columns.

## Requirements

- Input file must have a `.csv` extension
- Column is a digit
- Go 1.21+ (to build from source)

## Build

```bash
go build .
```

## Dependencies

- [nyaruka/phonenumbers](https://github.com/nyaruka/phonenumbers) — Go port of Google's libphonenumber