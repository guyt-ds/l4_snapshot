# Hyperliquid Go interview starter

A small Go workspace for preparing for a two-hour coding interview with Hyperliquid node data. The original data files stay outside this repository; `AGENTS.md` contains the supplied format notes and processing guidance.

## Current behavior

The starter program validates a data root and checks that it contains `l4_snapshots` and `node_raw_book_diffs_by_block`. It does not read or modify data files yet.

## Run

From PowerShell, pass the root directory containing both data folders:

```powershell
go run . -data-dir "C:\path\to\NODE_EXAMPLE_DATA"
```

Alternatively, set `HYPERLIQUID_DATA_DIR` and run `go run .`.

## Data and processing notes

- Snapshots are JSON files under `l4_snapshots/hourly/<date>/<hour>/`.
- Raw book diffs are Zstandard (`.zst`) files under `node_raw_book_diffs_by_block/hourly/<date>/`.
- Stream large inputs instead of loading whole files into memory. The extracted diff files can be very large.
- Keep prices and sizes as exact decimal text or another exact representation; do not use `float64` for financial arithmetic.
- Preserve block and event order when replaying diffs, and identify orders by `(coin, oid)`.
- A snapshot and diff sequence can be replayed together only when their block ranges are compatible and the diff sequence is complete.

## Branch workflow

Keep `main` as the baseline. Create a feature branch for each change, then push it with:

```powershell
git switch -c feature/short-description
git push -u origin feature/short-description
```
