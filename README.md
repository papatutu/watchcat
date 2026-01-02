# Watchcat

A simple CLI tool written in Go that periodically checks connectivity to an endpoint and executes a command upon failure.

## Installation

```bash
go build -o watchcat
```

## Usage

```bash
./watchcat -url <endpoint> -exec <command> [options]
```

### Flags:

- `-url`: The endpoint to check. Supports `http://`, `https://`, `tcp://`, or `icmp://`.
- `-exec`: The command to execute when the check fails (e.g., restart service).
- `-interval`: The duration to wait between checks. Valid time units are "s" (seconds), "m" (minutes), "h" (hours). Example: `30s`, `5m`. (default `10s`).
- `-timeout`: The maximum duration to wait for a connection before considering it a failure. (default `5s`).
- `-fails`: The number of consecutive failed checks required to trigger the execution command. This helps prevent false positives due to temporary network blips. (default `3`).

### Examples:

Check Google every 5 seconds, if it fails 3 times, print a message:

```bash
./watchcat -url https://google.com -interval 5s -exec "echo 'Connection lost!'"
```

Check a TCP port and restart a VPN if it fails:

```bash
./watchcat -url tcp://10.10.13.1:51820 -exec "wg-quick down wgclient && wg-quick up wgclient"
```

Check connectivity using ICMP (Ping):

```bash
./watchcat -url icmp://8.8.8.8 -exec "echo 'Internet is down!'"
```
