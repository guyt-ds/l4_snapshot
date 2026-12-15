# Hyperliquid L4 interview dataset

## 1. Purpose

This dataset is used for a Nexus technical interview preparation exercise. The exercise is to understand Hyperliquid order-book data and use it to calculate metrics.

The project uses Go.

The goal is to understand the input data, its structure, and the information that can be derived from it.

## 2. Directory structure

The extracted data root contains two datasets:

```text
<data-root>/
├── l4_snapshots/
│   └── hourly/
│       └── <YYYYMMDD>/
│           └── <hour>/
│               └── <block_number>.json
└── node_raw_book_diffs_by_block/
    └── hourly/
        └── <YYYYMMDD>/
            └── <hour>.zst
```

Dates are represented by `YYYYMMDD` directories. Hours are represented as numeric names without leading zeroes. Snapshot files are grouped inside hour directories and named by block number. Raw diff files are grouped directly inside each date directory, with one compressed file per hour.

The extracted root found under Downloads is:

`%USERPROFILE%\Downloads\node_example_data\node_example_data`

The `l4_snapshots` directory contains point-in-time books. The `node_raw_book_diffs_by_block` directory contains changes to resting orders over time.

## 3. File formats, sizes, and compression

Snapshot files are uncompressed JSON. Their contents begin as a JSON array of order objects. Eight representative files were about 86.8–88.3 MB each. This is a sample range, not a measurement of every snapshot.

Raw diff files use the `.zst` extension and are Zstandard-compressed. Sampled file signatures were `28 B5 2F FD`, the Zstandard frame signature. Eight representative compressed files were about 156–400 MB. Sizes vary, and this is not a full-dataset range or average.

The uncompressed diff size and compression ratio have not been established.

## 4. Snapshot data

An L4 snapshot is the resting order book at a particular point in time. It records orders that are in the book then; it is not order history.

Each order contains:

| Field | Meaning | Data type |
|---|---|---|
| `block_number` | Snapshot block | Integer |
| `block_time_ms` | Snapshot time in milliseconds | Integer |
| `coin` | Market name | String |
| `side` | `B` for bid (buy), `A` for ask (sell) | String |
| `oid` | Order ID | Integer |
| `user` | User address | String |
| `px` | Order price | String |
| `sz` | Remaining order size | String |

`coin` identifies the market. An `oid` is not globally unique; together, `(coin, oid)` identify an order. The size is what remains, not the original order size. The snapshot does not give the creation time of each order, and orders are not necessarily sorted by price.

### Corresponding Go data type

```go
type SnapshotOrder struct {
    BlockNumber int64  `json:"block_number"`
    BlockTimeMs int64  `json:"block_time_ms"`
    Coin        string `json:"coin"`
    Side        string `json:"side"`
    OID         int64  `json:"oid"`
    User        string `json:"user"`
    Px          string `json:"px"`
    Sz          string `json:"sz"`
}
```

Prices and sizes are represented as strings in the input data.

## 5. Raw book diff data

Raw diffs describe changes to resting orders.

The data is JSON Lines: each line is a block object with:
- `local_time`
- `block_time`
- `block_number`
- `events`

Each event contains:
- `user`
- `oid`
- `coin`
- `side`
- `px`
- `raw_book_diff`

The `raw_book_diff` structure depends on the change type.

### Event types

**New**
- Adds a resting order.
- Contains its price and size.
- May include `insertBefore`, which describes order-book positioning relative to another order, not a trade.

**Update**
- Changes an order's remaining size.
- Contains `origSz` and `newSz`.
- An update may be a partial fill, but does not by itself establish that a fill occurred.

**Remove**
- Removes an order.
- The event does not establish whether it was cancelled, fully filled, or removed for another reason.

### Corresponding Go data types

```go
type DiffBlock struct {
    LocalTime   string     `json:"local_time"`
    BlockTime   string     `json:"block_time"`
    BlockNumber int64      `json:"block_number"`
    Events      []DiffEvent `json:"events"`
}

type DiffEvent struct {
    User         string          `json:"user"`
    OID          int64           `json:"oid"`
    Coin         string          `json:"coin"`
    Side         string          `json:"side"`
    Px           string          `json:"px"`
    RawBookDiff  json.RawMessage `json:"raw_book_diff"`
}

type NewOrderDiff struct {
    Sz          string `json:"sz"`
    InsertBefore *int64 `json:"insertBefore,omitempty"`
}

type UpdateOrderDiff struct {
    OrigSz string `json:"origSz"`
    NewSz  string `json:"newSz"`
}
```

`RawBookDiff` can represent different JSON structures:
- The string `"remove"`.
- An object containing `new`.
- An object containing `update`.

The Go types above describe the data fields and their meaning.

## 6. Relationship between snapshots and diffs

A snapshot gives the book state at one point in time; raw diffs describe subsequent changes.

Applying later diffs to a compatible snapshot can update that book state. This requires all intervening diffs and the correct block order and event order.

Missing diffs mean the later state cannot be reliably reconstructed from that snapshot.

## 7. Examples of possible calculations

The snapshot contains enough information to calculate several metrics. These calculations can be performed separately for each market (`coin`).

### Basic order-book metrics

**Best bid**
- The highest available buy price.
- Example: if buy orders exist at 100, 101, and 99, the best bid is 101.

**Best ask**
- The lowest available sell price.
- Example: if sell orders exist at 102, 103, and 101.5, the best ask is 101.5.

**Spread**
- The difference between the best ask and best bid.
- Formula: `Best Ask - Best Bid`.
- Example: `101.5 - 101 = 0.5`.

**Mid-price**
- The midpoint between the best bid and best ask.
- Formula: `(Best Bid + Best Ask) / 2`.
- Example: `(101 + 101.5) / 2 = 101.25`.

**Spread in basis points (bps)**
- Measures the spread relative to the mid-price.
- Formula: `(Spread / Mid-price) × 10,000`.
- Useful for comparing markets with different price levels.

### Order and size metrics

**Order count**
- Total number of resting orders in a market.
- Can also be separated into bid order count and ask order count.

**Bid volume**
- Sum of the remaining sizes of all buy orders in a market.

**Ask volume**
- Sum of the remaining sizes of all sell orders in a market.

**Largest order**
- The individual order with the largest remaining size.
- Can be examined separately for bids and asks.

### Market depth

Market depth describes how much order size is available near the best prices.

Examples:
- Total buy size within 1% below the best bid.
- Total sell size within 1% above the best ask.
- Comparing available buy-side and sell-side depth.

These metrics help describe how much order size is available near the current market price.

### Changes over time

The raw diffs provide information about changes to resting orders.

Examples of things that can be examined:
- Number of new orders over a period.
- Number of removed orders over a period.
- Number of size updates over a period.
- Changes in total bid and ask size.
- Changes in best bid, best ask, and spread over time.

These are examples of possible analyses, not additional fields directly stored in a snapshot.

## 8. Important data distinctions

- A snapshot describes the current resting book, not order history.
- An order's `sz` is its remaining size.
- An update does not necessarily mean a trade occurred.
- A remove event does not explain why an order disappeared.
- `coin` identifies the market; `oid` alone does not uniquely identify an order.
- Snapshot metrics describe one point in time.
- Diff data describes changes over time.
- The input data is the source of truth; do not assume fields or structures that are not present in it.