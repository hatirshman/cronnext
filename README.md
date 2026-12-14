# cronnext

Next-run planner for standard five-field cron expressions. One static binary,
no dependencies, timestamps you can paste into a scheduler check.

```
$ go build -o cronnext .
$ ./cronnext --count 5 "0,15,30,45 * * * *"
2024-03-01 10:15 UTC
2024-03-01 10:30 UTC
2024-03-01 10:45 UTC
2024-03-01 11:00 UTC
2024-03-01 11:15 UTC
```

## How it works

Each field expands into a bitmap of allowed values. `Next` starts one minute
after the reference time and walks forward until all five fields match,
giving up after four years of minutes. Times are evaluated in the location
of the reference timestamp.

## Field syntax

| Position | Field | Range | Notes |
| --- | --- | --- | --- |
| 1 | minute | 0-59 | |
| 2 | hour | 0-23 | |
| 3 | day of month | 1-31 | |
| 4 | month | 1-12 | |
| 5 | day of week | 0-7 | 0 and 7 are Sunday |

Per field: `*`, single values, `a-b` ranges, `a,b,c` lists, and `/step`
suffixes such as `*/15` or `10-50/10`.

## Options

| Flag | Default | Meaning |
| --- | --- | --- |
| `--count` | 5 | runs to print |
| `--from` | now | reference time, RFC3339 |

Flags come before the expression; every positional argument after the flags
is treated as one expression.

## Piped input

With no expression on the command line the tool reads one per stdin line,
skipping blanks and `#` comments, and labels each block:

```
$ printf '*/30 * * * *\n0 3 * * 1\n' | ./cronnext --count 1 --from 2024-03-01T10:07:00Z
# */30 * * * *
2024-03-01 10:30 UTC
# 0 3 * * 1
2024-03-04 03:00 UTC
```

## Exit codes

`0` on success. `1` for a parse error, an unreadable `--from` value, or an
expression that never fires inside the search horizon.

## Development

```
go vet ./...
go test ./...
```

## Limitations

Day-of-month and day-of-week are ORed when both are restricted, matching
classic cron. Seconds and `@daily`-style shortcuts are not supported.
