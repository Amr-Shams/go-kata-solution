package main

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"os"
)

type Row struct {
	ID   int
	Data []byte
}

type MockDB struct {
	Connected bool
}

func (r *Row) Close() error {
	fmt.Println("Closing Row...")
	r.ID = 0
	r.Data = nil
	return nil
}
func (db *MockDB) Close() error {
	fmt.Println("Closing DB Connection...")
	db.Connected = false
	return nil
}
func (db *MockDB) QueryContext(ctx context.Context) (*MockRows, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		return &MockRows{Cursor: 0, Limit: 100000}, nil
	}
}

type MockTx struct {
	Active bool
}

func (tx *MockTx) Close() error {
	fmt.Println("Closing Transaction...")
	tx.Active = false
	return nil
}
func (tx *MockTx) Begin() error {
	tx.Active = true
	fmt.Println("Starting New Transaction...")
	return nil
}
func (tx *MockTx) Commit() error {
	fmt.Println("Committing Transaction...")
	tx.Active = false
	err := fmt.Errorf("Commit failed: %w", errors.New("Commit failed"))
	if rand.Intn(10)%2 == 0 {
		return err
	}
	return nil
}

func (tx *MockTx) Rollback() error {
	if tx.Active {
		fmt.Println("Rolling back Transaction!")
		tx.Active = false
	}
	return nil
}

type MockRows struct {
	Cursor   int
	Limit    int
	IsClosed bool
}

func (r *MockRows) Next() bool {
	return r.Cursor < r.Limit && !r.IsClosed
}

func (r *MockRows) Scan() (Row, error) {
	r.Cursor++
	return Row{ID: r.Cursor, Data: fmt.Appendf(nil, "Data for Row %d", r.Cursor)}, nil
}

func (r *MockRows) Close() error {
	fmt.Println("Closing Rows Iterator...")
	r.IsClosed = true
	return nil
}

func BackupDatabase(ctx context.Context, dbURL, filename string) (err error) {
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := f.Close(); closeErr != nil {
			err = errors.Join(err, closeErr)
		}
	}()

	sqlDB := MockDB{Connected: true}
	defer func() {
		if closeErr := sqlDB.Close(); closeErr != nil {
			err = errors.Join(err, closeErr)
		}
	}()

	tsx := MockTx{}
	tsx.Begin()
	var committed bool
	defer func() {
		if !committed {
			if rbErr := tsx.Rollback(); rbErr != nil {
				err = errors.Join(err, rbErr)
			}
		}
	}()

	rows, err := sqlDB.QueryContext(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := rows.Close(); closeErr != nil {
			err = errors.Join(err, closeErr)
		}
	}()

	for rows.Next() {
		if err := ctx.Err(); err != nil {
			return err
		}

		row, errScan := rows.Scan()
		if errScan != nil {
			return errScan
		}

		if _, errWrite := fmt.Fprintln(f, string(row.Data)); errWrite != nil {
			return errWrite
		}
		row.Close()
	}

	if err = tsx.Commit(); err != nil {
		return err
	}

	committed = true
	return nil
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	fmt.Println("--- Starting Kata 19: The Cleanup Chain ---")

	err := BackupDatabase(ctx, "postgres://localhost:5432", "db_backup.txt")

	if err != nil {
		fmt.Printf("\nRESULT: Backup failed with error(s):\n%v\n", err)
	} else {
		fmt.Println("\nRESULT: Backup completed successfully!")
	}
}
