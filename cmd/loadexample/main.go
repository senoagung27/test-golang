package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"soal-test-tahap-2-rest-api-golang/internal/config"
	"soal-test-tahap-2-rest-api-golang/internal/database"
)

func main() {
	path := flag.String("f", "example_data.sql", "path ke file SQL (boleh multi-pernyataan)")
	flag.Parse()

	cfg := config.Load()

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}

	raw, err := os.ReadFile(*path)
	if err != nil {
		log.Fatalf("read %s: %v", *path, err)
	}

	stmts := stripCommentsAndSplitStatements(string(raw))
	if len(stmts) == 0 {
		log.Fatal("no SQL statements found in file")
	}

	for i, q := range stmts {
		if r := db.Exec(q); r.Error != nil {
			log.Fatalf("statement %d: %v\n---\n%s\n---", i+1, r.Error, q)
		}
		fmt.Fprintf(os.Stderr, "ok (%d/%d)\n", i+1, len(stmts))
	}
	log.Printf("loaded %s (%d statements) via GORM/Postgres", *path, len(stmts))
}

// stripCommentsAndSplitStatements menghapus baris komentar -- dan memecah per ';'.
// Cocok untuk example_data.sql (tanpa ';' di dalam string).
func stripCommentsAndSplitStatements(sql string) []string {
	var buf strings.Builder
	for _, line := range strings.Split(sql, "\n") {
		trim := strings.TrimSpace(line)
		if trim == "" || strings.HasPrefix(trim, "--") {
			continue
		}
		buf.WriteString(line)
		buf.WriteByte('\n')
	}
	full := buf.String()
	var out []string
	for _, part := range strings.Split(full, ";") {
		s := strings.TrimSpace(part)
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}
