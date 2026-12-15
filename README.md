# Mini Redis

A small Redis-compatible server written in Go. Speaks RESP over TCP on port `6379`.

## Run

```bash
go run .
```

## Supported commands

| Command | Description |
|---------|-------------|
| `SET key value` | Set a string value |
| `SET key value EX seconds` | Set a value with TTL |
| `GET key` | Get a string value |
| `DELETE key` | Delete a key |
| `INCR key` | Increment an integer value |
| `EXPIRE key seconds` | Set a TTL on an existing key |
| `TTL key` | Remaining TTL in seconds (`-1` no expiry, `-2` missing) |
| `MULTI` / `EXEC` / `DISCARD` | Simple transaction queue |
| `SUBSCRIBE channel` | Subscribe to a pub/sub channel |
| `PUBLISH channel message` | Publish a message to a channel |

Persistence: write commands are appended to `appendonly.aof` and replayed on startup.

## Example with redis-cli

```bash
# terminal 1
go run .

# terminal 2
redis-cli -p 6379
127.0.0.1:6379> SET hello world
+Set success
127.0.0.1:6379> GET hello
$5
world
127.0.0.1:6379> INCR counter
$1
1
127.0.0.1:6379> EXPIRE hello 10
+Ok
127.0.0.1:6379> TTL hello
:10
```

## Tests

```bash
go test ./...
```
