# Port Scanner

Concurrent TCP port scanner written in Go with an interactive terminal progress bar. Zero external dependencies — uses only the standard library.

## Features

- **Concurrent scanning** — configurable worker pool (default: 1024 workers)
- **Configurable timeout** — adjustable per-port connection timeout
- **Flexible port range** — scan any range of ports
- **Real-time progress bar** — visual feedback in the terminal

## Installation

Requires Go 1.26+.

```bash
go build -o port-scanner .
```

## Usage

```bash
./port-scanner [flags] <target>
```

### Examples

```bash
# Scan default ports 1-4096
./port-scanner example.com

# Scan a specific range
./port-scanner -start 80 -end 443 example.com

# Adjust concurrency and timeout
./port-scanner -workers 512 -timeout 1s example.com
```

### Flags

| Flag        | Type     | Default | Description                  |
|-------------|----------|---------|------------------------------|
| `-target`   | `string` | `""`    | Target host to scan          |
| `-workers`  | `int`    | `1024`  | Number of concurrent workers |
| `-timeout`  | `duration` | `500ms` | Per-port connection timeout  |
| `-start`    | `int`    | `1`     | Start of port range          |
| `-end`      | `int`    | `4096`  | End of port range            |

The target can be passed either as `-target host` or as a positional argument after all flags.

## How It Works

1. A generator goroutine sends port numbers into a buffered channel.
2. A pool of worker goroutines consume ports and attempt a TCP dial.
3. Results are collected into a slice; open ports are kept.
4. A progress bar goroutine updates every 100ms, showing `[████████░░░░...] 123/4096 (3.0%)`.
5. Upon completion, the list of open ports is printed.

## License

MIT
