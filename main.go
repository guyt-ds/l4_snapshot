package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	defaultDataDir := os.Getenv("HYPERLIQUID_DATA_DIR")
	dataDir := flag.String("data-dir", defaultDataDir, "root containing l4_snapshots and node_raw_book_diffs_by_block")
	flag.Parse()

	if *dataDir == "" {
		fmt.Fprintln(os.Stderr, "No data directory configured. Set HYPERLIQUID_DATA_DIR or pass -data-dir.")
		flag.Usage()
		os.Exit(2)
	}

	abs, err := filepath.Abs(*dataDir)
	if err != nil {
		fatalf("resolve data directory: %v", err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		fatalf("data directory %q: %v", abs, err)
	}
	if !info.IsDir() {
		fatalf("data path is not a directory: %q", abs)
	}

	for _, name := range []string{"l4_snapshots", "node_raw_book_diffs_by_block"} {
		child := filepath.Join(abs, name)
		childInfo, err := os.Stat(child)
		if err != nil || !childInfo.IsDir() {
			fatalf("expected data directory %q under %q", name, abs)
		}
	}

	fmt.Printf("Hyperliquid data directory found: %s\n", abs)
	fmt.Println("Found l4_snapshots and node_raw_book_diffs_by_block.")
	fmt.Println("No data files were read.")
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
