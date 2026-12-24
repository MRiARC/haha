# haha

A ha-ha is a sunken wall in a garden: a ditch with a wall at the bottom, invisible from the house, that stops animals getting in without blocking the view. A boundary you cannot see.

It is also the laugh.

**Bridge the fuck up.**

## What it does

haha is a small daemon that runs on your own machine. A hosted AI agent connects to it over one outbound connection, and can then read your code, write files and run commands, inside limits you wrote in a YAML file.

The daemon dials out. Nothing listens on your machine and no port is open, so when the daemon is off there is nothing for anyone to connect to.

Every write shows you the diff and waits for a `y`. Every action goes in a log.

## What v1 does and does not protect against

v1 does four things:

- anything the policy file does not match is denied, never allowed
- a write prints the diff and waits for your answer before it touches the file
- every read, write and command is logged, with the agent, the session and the time
- the last write can be undone

v1 is not a sandbox. It does not contain a program that is already running on your machine. It does not stop an approved `exec` from doing anything a shell can do, and it shows no diff for a command: if you approve `rm -rf ~/code`, it runs. It is not a substitute for not running code you do not trust.

The honest one-line version: haha limits what the agent may touch, and asks you before the changes you said you wanted to be asked about. It does not make your machine safe.

## The build path

Eleven milestones, in order. Each one is about an hour of work. Each one names the Go you learn by doing it, and how you know it is finished. Do not skip ahead: every milestone ends with something you can run and see.

### 1. Module and config loading

- **Goal:** `haha init` writes a starter `policy.yaml`, and `haha check` reads it back and prints what it parsed.
- **Go:** modules and `go mod init`, structs, struct tags, `os.ReadFile`, returning errors instead of panicking, a YAML library (`gopkg.in/yaml.v3`).
- **Done when:** `haha init && haha check` prints the rules in the file, and a policy file with a typo in it fails with a message that names the line.

### 2. A TCP listener that echoes

- **Goal:** the daemon listens on `127.0.0.1:7777`, prints what it receives, and sends it back.
- **Go:** `net.Listen`, `net.Conn`, one goroutine per connection, `bufio.Scanner`, `defer` for closing things.
- **Done when:** you type a line into `nc 127.0.0.1 7777` and see it come back, and two connections open at once both work.

### 3. An outbound websocket client with reconnect

- **Goal:** the daemon connects out to a URL instead of listening, and reconnects with a growing delay when the connection drops.
- **Go:** `net/url`, a websocket library (`github.com/coder/websocket`, formerly `nhooyr.io/websocket`, or `github.com/gorilla/websocket`), `context.Context`, `time.Timer`, retry with backoff.
- **Done when:** you kill the server, watch the daemon retry every few seconds, start the server again, and see it connect without restarting the daemon.

### 4. JSON message framing

- **Goal:** one typed request and one typed response, sent as JSON objects, with an id that ties the answer to the question.
- **Go:** `encoding/json`, struct tags, `json.Marshal` and `json.Unmarshal`, a `kind` field instead of guessing, `errors.Is`.
- **Done when:** a request with an unknown `kind` gets a JSON error back instead of silence, and two requests in flight both get the right answer.

### 5. Reading a file behind a policy check

- **Goal:** a `read` request returns the contents of a path, but only if a rule allows that path.
- **Go:** `path/filepath`, `filepath.Clean`, `filepath.Match`, `os.ReadFile`, table tests with the `testing` package.
- **Done when:** a file inside an allowed glob is returned, a file outside it comes back "denied by policy", and the refusal has a test.

### 6. Writing a file with a diff preview

- **Goal:** a `write` request shows a unified diff of what would change, before anything is written.
- **Go:** `os.ReadFile` and `os.WriteFile`, building a diff by hand (longest common subsequence) or with a library, writing to a temp file and `os.Rename` for a safe replace.
- **Done when:** writing an existing file prints a diff with `+` and `-` lines, and a write that changes nothing prints nothing and does not touch the file.

### 7. The approval prompt on the terminal

- **Goal:** before a write lands, the terminal asks `apply? [y/N/a]` and only `y` or `a` goes ahead.
- **Go:** reading `os.Stdin` while another goroutine is serving, channels, `select`, `context` cancellation, `sync.Mutex`.
- **Done when:** `n` leaves the file untouched, no answer within 60 seconds means no, and the agent's request gets a "denied by user" answer instead of hanging forever.

### 8. Appending an "always" answer back into the policy file

- **Goal:** answering `a` writes a new rule into `policy.yaml`, so the next identical write does not ask.
- **Go:** `yaml.Node` and marshalling back to YAML, appending to a slice, writing a file atomically, deciding what you will not preserve and saying so.
- **Done when:** answer `a` once, run the same write again and it goes through with no prompt, and `haha check` still parses the file afterwards.

### 9. A SQLite audit log

- **Goal:** every request, decision and result goes into a local SQLite file, and `haha log` reads the last 20 back.
- **Go:** `database/sql`, a driver (`modernc.org/sqlite` is pure Go, so no cgo), `Exec` and `Query`, `CREATE TABLE IF NOT EXISTS` as your first migration, formatting time.
- **Done when:** `haha log` prints time, kind, path and decision for the last 20 actions, and the log is still there after a restart.

### 10. Undo the last write

- **Goal:** `haha undo` puts back the bytes the last write replaced.
- **Go:** storing the previous bytes as a blob in SQLite, `[]byte`, transactions, wrapping errors with `fmt.Errorf` and `%w`.
- **Done when:** write a file, undo it, and the bytes are exactly what they were before. Undo again and it says there is nothing to undo.

### 11. A CLI client that plays the agent

- **Goal:** a second binary that connects, sends `read`, `write` and `exec`, and prints the answers, so the whole loop can be demoed with no hosted agent at all.
- **Go:** sharing code between two binaries with an `internal/` package, the `flag` package (or `cobra`), exit codes, a small `bufio` loop for a REPL.
- **Done when:** with the daemon running and a policy file in place, `haha-client read README.md` prints the file, `haha-client write notes.md` shows the diff in the daemon's terminal, and `haha-client exec "go test ./..."` runs it.

When you are stuck for more than twenty minutes, send the error message and the smallest file that shows it. Getting unstuck is part of the work, not a failure.

The policy format is in [docs/policy.md](docs/policy.md) and the design is in [docs/design.md](docs/design.md).
