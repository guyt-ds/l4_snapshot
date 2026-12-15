# Hyperliquid L4 Snapshot

A minimal Go starter for the Hyperliquid L4 Snapshot interview exercise. It currently validates the configured local data directory; it does not parse or process data files. Keep the original data outside the repository.

## Requirements

Go 1.22 or later.

## Configure and run

From PowerShell in the project directory, pass the data root with `-data-dir`:

```powershell
go run . -data-dir "$env:USERPROFILE\Downloads\NODE_EXAMPLE_DATA\node_example_data"
```

Alternatively, set `HYPERLIQUID_DATA_DIR` for the current PowerShell session and run the app without the flag:

```powershell
$env:HYPERLIQUID_DATA_DIR = "$env:USERPROFILE\Downloads\NODE_EXAMPLE_DATA\node_example_data"
go run .
```

The configured root must contain `l4_snapshots` and `node_raw_book_diffs_by_block`. The application only validates these directories and does not read the data files.

## Build and test

```powershell
go build ./...
go test ./...
```

## Data notes

The supplied layout is `l4_snapshots/hourly/<date>/<hour>/<block>.json` and `node_raw_book_diffs_by_block/hourly/<date>/<hour>.zst`. Raw diff files have the Zstandard frame signature (`28 B5 2F FD`). Go's standard library does not include a Zstandard decoder; when file reading is needed, use a streaming Zstandard reader and close it with the underlying file. Decode JSON incrementally from that reader. Avoid `bufio.Scanner`'s default token limit for large JSON lines.

Keep any future processing bounded in memory, preserve input block/event order, retain prices and sizes as exact decimal text or another exact representation, and key orders by `(coin, oid)`. Do not copy or alter the original data files.
