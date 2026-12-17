# diskguard-cli

A small Go CLI that fails a command when a mount point is fuller than you allow. It is meant for deploy scripts and cron jobs: check the disk first, then let the exit code decide whether the job keeps going.

```
$ go run . /var --max 85
/var: 62.4% used (ok)
  total 98.2 GiB, free 36.9 GiB
```

## Install

```
go install github.com/etteqatar/diskguard-cli@latest
```

Or build it from a checkout:

```
go build -o diskguard .
./diskguard /var --max 85
```

## How it works

1. `syscall.Statfs` reads the filesystem that holds the path you passed.
2. Used space is total blocks minus the blocks still available to normal users.
3. The percentage is compared with `--warn` and `--max`.
4. The result becomes the exit code, so a shell script can branch on it.

Only the filesystem behind the path is measured, so pass the mount point (`/var`, `/data`) rather than a single file.

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--max` | `85` | percentage that makes the check critical |
| `--warn` | `75` | percentage that makes the check warn |
| `--json` | `false` | print a JSON report instead of text |

## Exit codes

| Code | State | Typical use |
| --- | --- | --- |
| `0` | ok | carry on |
| `1` | warn | carry on, but log a line |
| `2` | critical | stop the job |
| `3` | error | bad flag or unreadable path |

## JSON output

```
$ go run . --json /var
{
  "path": "/var",
  "used_percent": 62.4,
  "state": "ok",
  "total_bytes": 105430016000,
  "free_bytes": 39630041088
}
```

## Development

```
gofmt -l .
go vet ./...
go test ./...
```

The tests cover the threshold classification, the argument handling and the statfs wrapper. They run on any Unix host without extra setup.

## Limitations

- Unix only, because `syscall.Statfs` is not available on Windows.
- One reading per run; no history, no alerting, no config file.
- Reports the whole filesystem, not a single directory tree inside it.
