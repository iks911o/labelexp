# labelexp

labelexp reads a labeled JSONL dump and writes a compact CSV for review. Rows come out sorted by label then id so two exports diff cleanly.

## Quick start

```
go build -o labelexp .
./labelexp data.jsonl --out review.csv --summary
```

```
$ ./labelexp data.jsonl --out review.csv --summary
billing-question         3
webhook-retry            2
account-locked           1
```

`--out -` writes the table to stdout instead of a file.

## Input

One JSON object per line. Blank lines and lines starting with `#` are skipped.

```
{"id":"evt_01","text":"card declined\nafter retry","label":"Billing Question","confidence":0.91,"tags":["webhook","retry"]}
{"id":"evt_02","text":"webhook delivered twice","label":"webhook retry","confidence":0.64}
```

`id`, `text` and `label` are required. `confidence` must sit in 0..1. Labels are lowercased and inner spaces become dashes, so `Billing Question` lands as `billing-question`.

## Options

| flag | default | meaning |
| --- | --- | --- |
| `--out` | `-` | csv destination, `-` means stdout |
| `--label` | empty | comma separated label filter |
| `--min-confidence` | `0` | drop rows below the score, unscored rows go too |
| `--summary` | off | print label counts to stderr |

## Output

```
id,label,text,confidence,tags
evt_01,billing-question,card declined after retry,0.910,webhook|retry
```

Newlines inside `text` collapse to single spaces, tags join with `|`, and quoting is left to `encoding/csv`.

## How it works

1. `ParseJSONL` decodes and validates each line, reporting the failing line number.
2. `Filter` applies the label set and the confidence floor.
3. `SortRecords` orders by label then id.
4. `WriteCSV` streams the table; `CountLabels` feeds `--summary`.

## Development

```
go vet ./...
go test ./...
```

Tests are table driven and live in `convert_test.go`.

## Limitations

Everything is held in memory, so a multi-gigabyte dump is not the target. Duplicate ids are not merged. License: MIT, see `LICENSE`.
