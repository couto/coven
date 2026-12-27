# Go Ramp-Up for JS/TS Developers

Companion to `ROADMAP.md`, aimed at getting you productive in Go fast enough
to build Stages 1–4 of `coven`. Target toolchain: Go 1.27.5 (pinned in
`mise.toml`). You do not need all of Go — you need the slice below.

## Mental model shifts

- **Compiled and static.** No runtime type juggling, no REPL. The compiler
  catches most things TS catches and more; if it builds, most of it works.
- **Values, not references.** Assigning a struct copies it. Slices and maps
  are small descriptors that point at shared backing data. Use pointers when
  you need to mutate or share.
- **No classes, no inheritance.** Structs hold data, methods attach to them,
  embedding composes them, interfaces describe behavior.
- **Errors are values.** No `throw`/`try`/`catch`. Functions return `error`
  and callers check it. `panic` is for programmer bugs only.
- **No `null`/`undefined`.** Every type has a zero value (`0`, `""`, `false`,
  `nil` for pointers/slices/maps/interfaces/funcs/chans).
- **Interfaces are structural and implicit.** No `implements` keyword; if the
  methods match, it satisfies the interface.
- **Boring and explicit is idiomatic.** `gofmt` decides formatting; unused
  variables and imports are compile errors; no ternaries, no optional
  chaining.

| JS/TS | Go |
|---|---|
| `const x: number = 1` | `x := 1` |
| `interface Foo {}` | `type Foo interface {}` (implicit) |
| `class A extends B` | struct + embedding |
| `throw` / `try` / `catch` | `return err` / `if err != nil` |
| `null` / `undefined` | `nil` + zero values |
| `Promise<T>` | `(T, error)`, sync by default; goroutines when needed |
| `JSON.stringify` / `parse` | `json.Marshal` / `json.Unmarshal` |
| `npm` + `package.json` | `go mod` + `go.mod` |
| `node file.ts` | `go run ./cmd/name` |
| `vitest` / `jest` | `go test ./...` |
| `.map` / `.filter` | `for ... range` loops |

## Toolchain and project layout

```sh
go mod init example.com/coven   # once per repo; creates go.mod
go run ./cmd/probe "hello"      # compile + run a package
go build ./...                  # build everything
go test ./... -race             # run all tests with race detector
go vet ./...                    # static checks
gofmt -w .                      # format (or: go fmt ./...)
```

- A **package** is a directory. All files in it share a namespace.
- `Capitalized` names are exported; `lowercase` names are package-private.
- `package main` with `func main()` is an executable; everything else is a
  library package imported by module path (`example.com/coven/internal/llm`).
- `internal/` packages can only be imported by code in the same module — a
  good default for harness internals.
- Dependencies live in the module cache (`~/go/pkg/mod`), recorded in
  `go.mod`/`go.sum`. `go get` adds one; you'll need very few.

## Core syntax you'll use daily

```go
var name string        // declare with zero value
count := 0             // short declaration, only inside functions
const MaxSteps = 20    // compile-time constant

if err := doSomething(); err != nil { // init statement scoped to the if
    return err
}

for i := 0; i < 10; i++ { /* ... */ }
for i, v := range items { /* index, copy of element */ }
for _, v := range items { /* ignore index */ }
for items != nil { /* while loop */ }  // Go has no "while" keyword
for range 3 { /* range over int: Go 1.22+ */ }

switch mode {           // no fallthrough by default
case "plan":
    // ...
default:
    // ...
}
```

### Structs and methods

```go
type Session struct {
    ID       string
    Messages []Message
}

// Pointer receiver: mutates the original.
func (s *Session) Add(m Message) {
    s.Messages = append(s.Messages, m)
}

// Value receiver: read-only view (copy).
func (s Session) Len() int { return len(s.Messages) }
```

Construct with `&Session{ID: "abc"}` or `new(Session)`. Use pointer receivers
when a method mutates or the struct is large; be consistent per type.

### Interfaces

```go
type Tool interface {
    Name() string
    Run(ctx context.Context, raw json.RawMessage) (string, error)
}
```

Any type with those exact methods satisfies `Tool` — no declaration needed.
Keep interfaces small and define them where they are **consumed**, not where
the concrete type lives. `any` is Go's `unknown`; `error` is just an
interface with `Error() string`.

### Slices and maps

```go
names := []string{"read", "edit"} // slice literal
names = append(names, "shell")    // append returns a slice; reassign it

tools := map[string]Tool{}        // init before writing; nil map write panics
v, ok := tools["read"]            // comma-ok lookup
delete(tools, "read")

for i, n := range names {
    names[i] = strings.ToUpper(n) // modify via index, not the copy n
}
```

- Array `[3]int` = fixed size, copied on assignment. Slice `[]int` =
  dynamic; what you almost always want.
- Nil slice is fine to `len`, `range`, and `append`; nil map reads return
  zero values, but writes panic. Use `make(map[K]V)` or a literal.

### Pointers

`p := &s` takes an address, `*p` dereferences, `p.ID` auto-dereferences. No
pointer arithmetic. Use pointers for mutation, large structs, and
"optional-ish" values (`*int` can be `nil`; `int` cannot).

### Strings and bytes

Strings are immutable byte sequences. `len(s)` is bytes, not characters;
`for _, r := range s` yields runes. Build strings with `strings.Builder`,
convert numbers with `strconv.Atoi`/`strconv.Itoa`, and reach for `strings`
(`Cut`, `Split`, `TrimSpace`, `HasPrefix`) before writing loops.

## Errors and cleanup

```go
func load(path string) (string, error) {
    b, err := os.ReadFile(path)
    if err != nil {
        return "", fmt.Errorf("load %s: %w", path, err)
    }
    return string(b), nil
}
```

- Return early on `err != nil`; the happy path stays unindented.
- `%w` wraps the cause: callers can use `errors.Is(err, os.ErrNotExist)` or
  `errors.As(err, &target)`.
- Never ignore an error with `_` unless truly intentional. Do not log and
  return the same error.
- `panic` is for impossible states; `log.Fatal` only in `main` at startup.
- `defer closeThing()` runs at function return, LIFO order. Use it for file
  closes, `resp.Body.Close()`, `cancel()`. Don't put `defer` in loops.
- Deferred arguments are evaluated when `defer` executes, not on return.

## Concurrency (just enough)

```go
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()
```

- `ctx` is passed as the first parameter to anything blocking: HTTP requests,
  `exec.CommandContext`, your own tool runners.
- `go func() { ... }()` starts a goroutine. Wait with `sync.WaitGroup` or
  channels; never fire and forget.
- Channels: `ch := make(chan string, 1)`; send `ch <- v`, receive `<-ch`;
  close from the sender only; `for v := range ch` ends when closed.
- `select` multiplexes channels and timeouts.
- `sync.Mutex` guards shared maps/counters; it's often simpler than channels.
- Race detector: `go test -race`.
- `signal.NotifyContext(context.Background(), os.Interrupt)` gives a context
  cancelled by Ctrl+C — wire this into the whole session early.

For the harness: stream in the current goroutine, use `ctx` to cancel the
model call and the shell tool, and only parallelize tool calls once the
sequential loop is solid.

## JSON, HTTP, and SSE

```go
type Message struct {
    Role    string `json:"role"`
    Content string `json:"content,omitempty"`
}

body, err := json.Marshal(req)
dec := json.NewDecoder(resp.Body)
if err := dec.Decode(&msg); err != nil { /* ... */ }
var raw json.RawMessage // holds arbitrary tool-call arguments
```

Only exported fields are marshalled; tags control names.

```go
req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
if err != nil {
    return err
}
req.Header.Set("Content-Type", "application/json")
req.Header.Set("Authorization", "Bearer "+os.Getenv("API_KEY"))

resp, err := http.DefaultClient.Do(req)
if err != nil {
    return err
}
defer resp.Body.Close()
if resp.StatusCode != http.StatusOK {
    b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
    return fmt.Errorf("api %s: %s", resp.Status, b)
}
```

- Reuse `http.DefaultClient` (or one client); never create a client per
  request. Use `ctx` for timeouts.
- **SSE streaming:** scan `resp.Body` with `bufio.Scanner`; call
  `sc.Buffer(make([]byte, 64*1024), 1024*1024)` so long lines fit; dispatch on
  blank lines; `strings.CutPrefix(line, "data: ")` then `json.Unmarshal`.
  Raise the scanner's max token size (default 64 KiB) or long SSE lines will
  error.

## Files and subprocesses

```go
b, err := os.ReadFile(path)
err = os.WriteFile(path, b, 0o644)
err = os.MkdirAll(filepath.Dir(path), 0o755)
entries, err := os.ReadDir(dir)
```

Path safety: the model supplies paths, so resolve with `filepath.Clean` /
`filepath.Abs` and verify the result stays under the workspace root using
`filepath.Rel`; reject `..` escapes. `filepath.Join` alone is not a sandbox.

```go
cmd := exec.CommandContext(ctx, "rg", "--line-number", pattern, dir)
cmd.Dir = workdir
out, err := cmd.CombinedOutput()
var exitErr *exec.ExitError
if errors.As(err, &exitErr) {
    // non-zero exit: still return out as the tool result, plus exit code
}
```

Bound output size (truncate or `io.LimitReader` when piping), always set a
timeout via `ctx`, and pass arguments as separate strings — never build a
shell string unless you intend to run a shell.

## Testing

```go
func TestEditReplacesOnce(t *testing.T) {
    t.Parallel()
    dir := t.TempDir()
    path := filepath.Join(dir, "a.txt")
    if err := os.WriteFile(path, []byte("hello"), 0o644); err != nil {
        t.Fatal(err)
    }
    // call your code, compare, t.Fatalf on mismatch
}
```

- Test files end in `_test.go`, live beside the code, and must be in the
  same package (or `package foo_test`).
- Table-driven tests: slice of `{name string; input, want ...}`, loop with
  `t.Run(tt.name, ...)`.
- `httptest.NewServer` fakes the model API; `t.TempDir()` gives scratch
  space; `go test ./... -race` is the default command.

## Traps that bite TS developers

- Unused local variables and imports are compile errors (use `_` to drop).
- `:=` inside `if`/`for`/`switch` can shadow an outer `err`; declare `err`
  outside or use `=`.
- Writing to a nil map panics. Init maps with `make` or a literal.
- `append` to a sub-slice can overwrite the parent's backing array; copy when
  that matters.
- `range` gives you a copy of each element; mutate via `s[i]`.
- A value-receiver method can't mutate the struct; use a pointer receiver.
- An interface holding a typed nil pointer is not `== nil`.
- Goroutines leak if nothing cancels them; always have an exit path and wait.
- Passing a struct to a function passes a copy — surprising after JS objects.
- Don't reach for generics, reflection, or frameworks yet; stdlib first.

## Learn now vs later

**Now:** slices/maps, structs/methods, interfaces, errors, `context`,
`encoding/json`, `net/http` + SSE, `os/exec`, `os`/`filepath`, `testing`,
`gofmt`/`go vet`.

**Later:** generics (when a concrete need appears), reflection, cgo,
`unsafe`, build tags, advanced channel patterns, plugin/architecture patterns
from OpenCode (we'll translate those conceptually).

## First hour

1. Skim the Tour of Go through "Concurrency" — focus on slices, methods,
   interfaces, errors, goroutines/channels.
2. Build `cmd/probe`: POST a JSON chat request, read the streaming response,
   print text deltas (Stage 1 of the roadmap).
3. Add a `Tool` interface and one `read_file` implementation with a
   `t.TempDir()` unit test.
4. Read `context`, `encoding/json`, `net/http`, and `os/exec` docs as needed.

Keep these handy: <https://go.dev/tour>, <https://gobyexample.com>,
<https://go.dev/doc/effective_go>, <https://go.dev/wiki/CodeReviewComments>,
<https://pkg.go.dev>, "Learn Go with Tests", "100 Go Mistakes".
