# Nexus Go interview starter

A minimal Go workspace for the two-hour Hyperliquid data interview. The project root is separate from the original data tree. `AGENTS.md` contains the interview context copied from `CODEX_CONTEXT.md`.

## Run

From PowerShell in this directory:

```powershell
go run . -data-dir "C:\Users\UTRIC\Downloads\NODE_EXAMPLE_DATA\NODE_EXAMPLE_DATA"
```

You can set `HYPERLIQUID_DATA_DIR` instead of passing `-data-dir`. The entry point only checks that the configured root and its `l4_snapshots` and `node_raw_book_diffs_by_block` directories exist. It does not read the data files.

## Data notes

The supplied layout is `l4_snapshots/hourly/<date>/<hour>/...json` and `node_raw_book_diffs_by_block/hourly/<date>/<hour>.zst`. Sample `.zst` files have the Zstandard frame signature (`28 B5 2F FD`). Go's standard library does not include a Zstandard decoder; when file reading is needed, use a streaming Zstandard reader and close it with the underlying file. Decode JSON incrementally from that reader. Avoid `bufio.Scanner`'s default token limit for large JSON lines.

Keep any future processing bounded in memory, preserve input block/event order, retain prices and sizes as exact decimal text or another exact representation, and key orders by `(coin, oid)`. Do not copy or alter the original data files.
