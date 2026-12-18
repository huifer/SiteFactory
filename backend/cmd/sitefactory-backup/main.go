package main

import (
	"database/sql"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

func main() {
	input := flag.String("db", "./data/sitefactory.db", "source SQLite database")
	output := flag.String("out", "", "backup SQLite database path")
	flag.Parse()
	if *output == "" {
		fail(fmt.Errorf("usage: backup --db SOURCE --out DEST"))
	}
	if err := os.MkdirAll(filepath.Dir(*output), 0755); err != nil {
		fail(err)
	}
	_ = os.Remove(*output)
	db, err := sql.Open("sqlite", *input+"?_pragma=busy_timeout(5000)")
	if err != nil {
		fail(err)
	}
	defer db.Close()
	if _, err = db.Exec(`VACUUM INTO ?`, *output); err != nil {
		fail(err)
	}
	fmt.Println(*output)
}
func fail(err error) { fmt.Fprintln(os.Stderr, "backup:", err); os.Exit(1) }
