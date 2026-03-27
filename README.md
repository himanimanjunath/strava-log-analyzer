# Strava Log Analyzer

Parses index data and reports the top indexes by size, shard count, and shard imbalance.

## Requirements

- Go 1.21+

## Setup
```bash
git clone https://github.com/himanimanjunath/strava-log-analyzer.git
cd strava-log-analyzer
go mod tidy
```

## Running

**Debug mode** (reads from local `indexes.json`):
```bash
go run . --debug
```

**Live API mode** (queries real endpoint):
```bash
go run . --endpoint <ENDPOINT>
```

The endpoint should be the hostname only, without `https://`. For example:
```bash
go run . --endpoint logs.example.com
```

## Flags

- `--debug` (default: false)  
  Read from local `indexes.json` instead of the live API

- `--endpoint` (needed if not using `--debug`)  
  API endpoint hostname (ex. logs.example.com)

- `--days` (default: 7)  
  Number of days of data to fetch


## Output

The program prints three sections:
- Top 5 largest indexes by size (GB)
- Top 5 indexes by shard count
- Top 5 least balanced indexes with recommended shard counts


