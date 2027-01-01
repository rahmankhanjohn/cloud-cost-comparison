# Cloud Cost Comparison

[![Go Version](https://img.shields.io/github/go-mod/go-version/rahmankhanjohn/cloud-cost-comparison)](https://github.com/rahmankhanjohn/cloud-cost-comparison)
[![License](https://img.shields.io/github/license/rahmankhanjohn/cloud-cost-comparison)](LICENSE)
[![Release](https://img.shields.io/github/v/release/rahmankhanjohn/cloud-cost-comparison)](https://github.com/rahmankhanjohn/cloud-cost-comparison/releases)
[![Build](https://img.shields.io/github/actions/workflow/status/rahmankhanjohn/cloud-cost-comparison/ci.yml)](https://github.com/rahmankhanjohn/cloud-cost-comparison/actions)

A Go tool for comparing 36-month cloud costs across providers (AWS, GCP, Azure) with volume discounts, cash-flow phasing, and savings analysis.

## Why this exists

FinOps teams need to answer: *"Which cloud provider is cheapest for our workload over 36 months?"* Most pricing calculators show list prices without volume discounts, don't model multi-year commitments, and don't show per-month cash flow. This tool addresses that gap.

Built from real operational experience managing cloud costs at Pico Public Cloud — where the difference between list price and actual billed cost can be 10-20% after volume discounts.

## How it works

The tool defines cost models per provider (hourly rate, monthly fee, data transfer, storage rates, volume discount tiers), runs a 36-month simulation, and ranks providers by total cost with savings analysis.

### Cost formula

```
monthly_cost = (hourly_rate × hours) + (storage_rate × GB) + 
               (transfer_rate × GB) + monthly_fee - discounts
```

Discounts are applied based on total monthly usage (hours + transfer GB + storage GB).

## Installation

```bash
go install github.com/rahmankhanjohn/cloud-cost-comparison/cmd/compare@latest
```

## Usage

```bash
# Basic comparison (730 hours/month, 1000 GB transfer, 500 GB storage)
compare

# Custom workload
compare --hours 1460 --transfer 5000 --storage 2000

# Custom time window (months 13-36 for years 2-3)
compare --start 13 --end 36

# Export provider summaries as CSV
compare --csv --start 13 --end 36 > comparison.csv

# Help
compare --help
```

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--hours` | 730 | Hours per month per instance |
| `--transfer` | 1000 | Data transfer per month (GB) |
| `--storage` | 500 | Storage per month (GB) |
| `--start` | 1 | Start month (1-36) |
| `--end` | 36 | End month (1-36) |
| `--csv` | false | Write one CSV summary row per provider |

CSV totals cover the selected window. Breakdown columns describe one month of
the steady-state allocation, and all cost columns are in USD.

### Example output

```
Cloud Cost Comparison Report
============================

Window: Months 1-36 (36-month analysis)

36-Month Total Cost by Provider:
--------------------------------
  GCP                 us-central1   $21,840.00  <-- CHEAPEST
  Azure               eastus        $23,400.00  (save $1,560.00 = 7.1% vs cheapest)
  AWS                 us-east-1     $25,200.00  (save $3,360.00 = 15.3% vs cheapest)

Monthly Cost Breakdown (First 6 Months):
----------------------------------------
  Provider            Region        Month 1     Month 2     Month 3     Month 4     Month 5
  GCP                 us-central1   $606.67     $606.67     $606.67     $606.67     $606.67
  Azure               eastus        $650.00     $650.00     $650.00     $650.00     $650.00
  AWS                 us-east-1     $700.00     $700.00     $700.00     $700.00     $700.00

Savings Analysis:
-----------------
  GCP                 us-central1   $21,840.00 (CHEAPEST)
  Azure               eastus        $23,400.00 (save $1,560.00 = 7.1% vs cheapest)
  AWS                 us-east-1     $25,200.00 (save $3,360.00 = 15.3% vs cheapest)

Cost Breakdown (Cheapest: GCP us-central1):
------------------------------------------
  Compute:         $251.12
  Storage:         $10.00
  Data Transfer:   $80.00
  Fixed Fee:       $0.00
  Discounts:       -$34.12
```

## Build

```bash
go build -o compare ./cmd/compare/
```

## Test

```bash
go test ./...
```

## License

MIT License
