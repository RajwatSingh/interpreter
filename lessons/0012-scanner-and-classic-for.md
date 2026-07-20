*Go · Lesson 12 · Writing an Interpreter in Go*

# Reading a line, then tokenising it

*`bufio.Scanner` for input, and the three-clause `for` that drains the lexer*

*This is the REPL — `repl.go`. It wires the lexer you built (Lessons 1–11) to a live prompt.*

Two things happen in the REPL's inner workings, and both are new. First, something has to **read a line the user types**. Second, once you have that line, something has to **pull tokens out of it one at a time until they run out**. Go has a stock tool for each:

```
scanner := bufio.NewScanner(in)   ← the line reader
...
for tok := l.NextToken(); tok.Type != token.EOF; tok = l.NextToken() {   ← the token drainer
```

## Part 1 — `bufio.Scanner`

`in` is an `io.Reader` — a stream of bytes (here, the keyboard). Raw bytes aren't convenient; you want *lines*. `bufio.NewScanner` wraps the reader and hands you lines on demand:[1]

```
scanner := bufio.NewScanner(in)

scanned := scanner.Scan()   // advance to the next line; returns false at end-of-input
if !scanned {
    return                  // user hit Ctrl-D — stop the REPL
}

line := scanner.Text()      // the line just read, as a string (no trailing newline)
```

The pattern is always the same two steps: **`Scan()` to advance, `Text()` to fetch**. `Scan()` returns a `bool` — `true` if it got something, `false` when the stream is done — which is exactly what you branch on to know when to quit.

> **Why not just read the string directly?** Because a stream doesn't hand you a string — it hands you bytes as they arrive, with no idea where a "line" ends. `Scanner` buffers those bytes and splits them at newlines for you. By default it splits by line; it can also split by word or rune, but line is what a REPL wants.

## Part 2 — the three-clause `for`

Go has only one loop keyword, `for`, but it wears several outfits. This is its **classic C-style** outfit, with three parts separated by semicolons:[2]

```
for  tok := l.NextToken() ;  tok.Type != token.EOF ;  tok = l.NextToken()  {
     └────────┬──────────┘   └──────────┬─────────┘   └────────┬────────┘
          init                     condition                  post
       (runs once,               (tested before             (runs after each
        before the loop)          every iteration)            iteration)
```

Trace one full pass, in order:

1. **init** — `tok := l.NextToken()` runs *once*. Grab the first token, declare `tok`.
2. **condition** — `tok.Type != token.EOF`. Is this token *not* the end marker? If true, run the body. If false, the loop is over.
3. **body** — `{ ... }` prints the token.
4. **post** — `tok = l.NextToken()`. Grab the *next* token (note `=`, not `:=` — `tok` already exists, we're reassigning).
5. Back to step 2 with the new `tok`. Repeat.

So it reads: "start with the first token; while it isn't EOF, print it and fetch the next." When the lexer finally returns an `EOF` token, the condition goes false and the loop exits — you've drained every token from the line.

> **Where `token.EOF` comes from:** it's the constant you defined in `token.go` (Lesson 8 / the token package). `token` is the *package name*, `EOF` is the constant — hence `token.EOF`, not `tok.EOF`. Writing `tok.EOF` would be a mistake: `tok` is a `Token` struct with fields `Type` and `Literal`, and it has no `EOF` field. The compiler would reject it.

## Why declare `tok` in the header at all?

Same reason as the `if` initializer from [Lesson 11](0011-if-initializer.html): scope. `tok` exists only inside the loop. It's a throwaway that carries one token from `NextToken()` into the body and out again — no reason to let it linger in the enclosing function.

```
for tok := l.NextToken(); tok.Type != token.EOF; tok = l.NextToken() {
    fmt.Fprintf(out, "%+v\n", tok)   // tok visible here
}
// tok does NOT exist here
```

The `%+v` verb prints the struct with its field names — `{Type:LET Literal:let}` — which is exactly what you want while debugging a lexer.

## The two nested together

In the real REPL, the line reader is the *outer* loop and the token drainer is the *inner* one:

```
for {                                    // outer: one pass per line typed
    fmt.Fprintf(out, PROMPT)
    if !scanner.Scan() { return }        // no more input → done
    line := scanner.Text()
    l := lexer.New(line)                 // fresh lexer for this line

    for tok := l.NextToken(); tok.Type != token.EOF; tok = l.NextToken() {
        fmt.Fprintf(out, "%+v\n", tok)   // inner: drain this line's tokens
    }
}
```

The outer `for {}` — with **no clauses at all** — is `for`'s third outfit: an infinite loop. It only ends via the `return` inside. So: loop forever, read a line, spin up a lexer, print all its tokens, repeat.

## Check yourself

**Q1. What does `scanner.Scan()` return?**

- A bool — true if it read a line, false at end
- The line of text itself
- The number of bytes read
- The next token from the lexer

<details><summary>Answer</summary>

A bool — true if it read a line, false at end

</details>

**Q2. In the three-clause `for`, how often does the init clause run?**

- Once, before the loop starts
- Once per iteration, before the body
- Once per iteration, after the body
- Every time the condition is false

<details><summary>Answer</summary>

Once, before the loop starts

</details>

**Q3. Why is it `token.EOF` and not `tok.EOF`?**

- `token` is the package; `EOF` is its constant
- `tok` is a typo for `token`
- Both work; it's a style choice
- `tok.EOF` reads a field on the struct

<details><summary>Answer</summary>

`token` is the package; `EOF` is its constant

</details>

**Q4. The post clause uses `=` not `:=`. Why?**

- `tok` already exists; we reassign it
- It declares a second `tok`
- `:=` isn't allowed in a for header
- They mean the same thing here

<details><summary>Answer</summary>

`tok` already exists; we reassign it — `:=` would try to declare it anew

</details>

## The win

You can now read the whole REPL loop. `bufio.Scanner` turns a byte stream into lines with the `Scan()`/`Text()` two-step. The three-clause `for` — *init; condition; post* — is the idiomatic way to run something to exhaustion, and here it drains your lexer one `NextToken()` at a time until it hits `token.EOF`. Nested inside a clauseless `for {}`, that's a working read-eval-print loop. You've connected everything from Lessons 1–11 into a program you can actually type at.

---

**Read next (primary source):** the [`bufio.Scanner`](https://pkg.go.dev/bufio#Scanner) package docs (see the `Scan`/`Text` example), and the Tour of Go [For](https://go.dev/tour/flowcontrol/1) and [For continued](https://go.dev/tour/flowcontrol/2) pages, which walk through all of `for`'s outfits including the infinite `for {}`.

**Ask me anything.** This closes out the lexer half of the book — the next chapter is the parser and its `ast` package. When you start it, `type Node interface { ... }` and Go's interfaces are the big new concept. Paste it when you get there.

- [1] `bufio.NewScanner` wraps an `io.Reader`; `Scan()` advances to the next token (a line by default) and returns false at end-of-input, and `Text()` returns the text of the current token. [Go docs, bufio.Scanner](https://pkg.go.dev/bufio#Scanner).
- [2] The three-clause `for` runs its init statement once, tests the condition before each iteration, and runs the post statement after each. [Go Language Specification, For statements](https://go.dev/ref/spec#For_statements).
