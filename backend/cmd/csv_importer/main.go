package main

import (
	"context"
	"encoding/csv"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"
)

type csvCopySource struct {
	reader *csv.Reader
	values []any
	err    error
}

func newCSVReader(file *os.File) *csv.Reader {
	reader := csv.NewReader(file)
	reader.TrimLeadingSpace = true
	reader.Comma = ';'
	reader.FieldsPerRecord = -1
	return reader
}

func readCSVHeader(reader *csv.Reader) ([]string, error) {
	header, err := reader.Read()
	if err != nil {
		return nil, err
	}

	columns := make([]string, 0, len(header))

	for _, column := range header {
		column = strings.TrimSpace(column)

		if column == "" {
			return nil, errors.New("csv header contains empty column name")
		}

		columns = append(columns, column)
	}

	reader.FieldsPerRecord = len(columns)

	return columns, nil
}

func newCSVCopySource(reader *csv.Reader) *csvCopySource {
	return &csvCopySource{
		reader: reader,
	}
}

func (s *csvCopySource) Next() bool {
	record, err := s.reader.Read()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return false
		}

		s.err = err
		return false
	}

	values := make([]any, len(record))

	for i, value := range record {
		value = strings.TrimSpace(value)

		if value == "" || strings.EqualFold(value, "null") {
			values[i] = nil
			continue
		}

		values[i] = value
	}

	s.values = values
	return true
}

func (s *csvCopySource) Values() ([]any, error) {
	return s.values, nil
}

func (s *csvCopySource) Err() error {
	return s.err
}

func parseTableName(value string) (pgx.Identifier, error) {
	parts := strings.Split(value, ".")

	if len(parts) != 2 {
		return nil, errors.New("table must be in format schema.table")
	}

	schema := strings.TrimSpace(parts[0])
	table := strings.TrimSpace(parts[1])

	if schema == "" || table == "" {
		return nil, errors.New("schema and table cannot be empty")
	}

	return pgx.Identifier{schema, table}, nil
}

func main() {
	var (
		csvPath  string
		table    string
		dsn      string
		truncate bool
	)

	flag.StringVar(&csvPath, "csv", "", "path to csv file")
	flag.StringVar(&table, "table", "", "target table in format schema.table")
	flag.StringVar(&dsn, "dsn", "", "postgres dsn")
	flag.BoolVar(&truncate, "truncate", false, "truncate table before import")
	flag.Parse()

	if csvPath == "" {
		fmt.Println("missing required flag: -csv")
		os.Exit(1)
	}

	if table == "" {
		fmt.Println("missing required flag: -table")
		os.Exit(1)
	}

	if dsn == "" {
		dsn = os.Getenv("DATABASE_DSN")
	}

	if dsn == "" {
		fmt.Println("missing database dsn: use -dsn or DATABASE_DSN env")
		os.Exit(1)
	}

	tableName, err := parseTableName(table)
	if err != nil {
		fmt.Println("invalid table:", err)
		os.Exit(1)
	}

	file, err := os.Open(csvPath)
	if err != nil {
		fmt.Println("failed to open csv:", err)
		os.Exit(1)
	}
	defer file.Close()

	reader := newCSVReader(file)

	columns, err := readCSVHeader(reader)
	if err != nil {
		fmt.Println("failed to read csv header:", err)
		os.Exit(1)
	}

	conn, err := pgx.Connect(context.Background(), dsn)
	if err != nil {
		fmt.Println("failed to connect to database:", err)
		os.Exit(1)
	}
	defer conn.Close(context.Background())

	tx, err := conn.Begin(context.Background())
	if err != nil {
		fmt.Println("failed to begin transaction:", err)
		os.Exit(1)
	}

	defer func() {
		_ = tx.Rollback(context.Background())
	}()

	if truncate {
		query := fmt.Sprintf(
			"TRUNCATE TABLE %s RESTART IDENTITY CASCADE",
			tableName.Sanitize(),
		)

		if _, err := tx.Exec(context.Background(), query); err != nil {
			fmt.Println("failed to truncate table:", err)
			os.Exit(1)
		}
	}

	source := newCSVCopySource(reader)

	inserted, err := tx.CopyFrom(
		context.Background(),
		tableName,
		columns,
		source,
	)
	if err != nil {
		fmt.Println("failed to import csv:", err)
		os.Exit(1)
	}

	if err := tx.Commit(context.Background()); err != nil {
		fmt.Println("failed to commit transaction:", err)
		os.Exit(1)
	}

	fmt.Printf("Successfully imported %d rows into %s\n", inserted, table)
}
