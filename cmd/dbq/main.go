// dbq is a throwaway operator tool: run one SQL statement against the lab DB
// and print the rows. Used to inspect agent_prompts / settings without psql.
package main

import (
	"fmt"
	"io"
	"os"

	"vulnhunter/engine/db"
)

func main() {
	var sql string
	if len(os.Args) >= 2 && os.Args[1] != "-" {
		sql = os.Args[1]
	} else {
		b, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintln(os.Stderr, "stdin:", err)
			os.Exit(2)
		}
		sql = string(b)
	}
	if sql == "" {
		fmt.Fprintln(os.Stderr, "usage: dbq <sql>   (or: dbq - < file.sql)")
		os.Exit(2)
	}
	dsn := os.Getenv("VH_DSN")
	if dsn == "" {
		fmt.Fprintln(os.Stderr, "VH_DSN is empty")
		os.Exit(2)
	}
	d, err := db.Open(dsn)
	if err != nil {
		fmt.Fprintln(os.Stderr, "open:", err)
		os.Exit(1)
	}
	rows, err := d.Query(sql)
	if err != nil {
		fmt.Fprintln(os.Stderr, "query:", err)
		os.Exit(1)
	}
	defer rows.Close()
	cols, _ := rows.Columns()
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			fmt.Fprintln(os.Stderr, "scan:", err)
			os.Exit(1)
		}
		for i, c := range cols {
			fmt.Printf("%s=%v\t", c, vals[i])
		}
		fmt.Println()
	}
	if err := rows.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "rows:", err)
		os.Exit(1)
	}
}
