*Go · Lesson 7 · Writing an Interpreter in Go*

# Why the `{` must hug the line

*Go's automatic semicolons, and the one brace style it allows*

*A syntax-rules aside — no book snippet needed.*

Short answer: **no**. This will not compile:

```
func (l *Lexer) next() token.Token
{                                    // ✗ syntax error
}
```

You must keep the opening brace on the signature line:

```
func (l *Lexer) next() token.Token {   // ✓ the only accepted form
}
```

In C, Java, or C#, both brace styles are your free choice. In Go, the choice was taken away — and for a specific mechanical reason, not just taste.

## Go inserts semicolons for you

Go's grammar actually *requires* semicolons to end statements, like C. You just never type them, because the lexer inserts them automatically as it scans.[1] The rule: a semicolon is auto-inserted after a line's final token when that token is one of these —

- an **identifier** (this includes type names like `int`, `token.Token`)
- a **literal** (a number, string, rune…)
- a keyword: `break`, `continue`, `fallthrough`, `return`
- one of: `++`  `--`  `)`  `]`  `}`

(Straight from the Go spec.[1] The gist: "if the newline comes after something that could end a statement, end it.")

## Watch it break your function

Your first line ends with `token.Token` — an identifier. So the lexer, before it ever reaches the brace, does this:

```
func (l *Lexer) next() token.Token;   ← semicolon inserted here!
{
}
```

Now read what Go actually sees: a function declaration that *ends* at the semicolon (no body), followed by a stray, meaningless `{ }` block sitting on its own. That's the syntax error.[2] Keeping the brace on the same line means the line's final token is `{` — which is *not* in the list above — so no semicolon is inserted, and the body attaches correctly.

> **Same rule, everywhere.** This isn't special to functions. You also can't put the opening brace of an `if`, `for`, `switch`, or `select` on the next line — same semicolon-insertion reason.[2] It's why *all* Go braces look like `… {`.

## The upside

Because the placement is fixed, Go code has exactly one brace style everywhere, and the built-in formatter `gofmt` enforces it for you — so you never argue about it and rarely think about it. You also almost never type a semicolon: the lexer's doing it silently on every line.

> **Rule of thumb to remember:** in Go, a newline usually *ends* the statement. So anything that must continue onto the next line — a brace, an operator, a function argument — has to be arranged so the line doesn't look finished. Braces go at the end of the line, not the start of the next one.

## Check yourself

**Q1. Can you put a function's `{` on the next line?**

- No, it will not compile
- Yes, both styles work fine
- Yes, but only for methods
- Only inside a switch statement

<details><summary>Answer</summary>

No, it will not compile

</details>

**Q2. Why does the next-line brace break?**

- A semicolon gets inserted automatically
- Braces must always be indented
- Go forbids all curly braces
- The function name becomes invalid

<details><summary>Answer</summary>

A semicolon gets inserted automatically

</details>

**Q3. A semicolon is auto-inserted when a line ends in…**

- An identifier or closing brace
- An opening curly brace only
- Any comma or opening paren
- A plus or minus sign

<details><summary>Answer</summary>

An identifier or closing brace

</details>

## The win

You now know Go allows exactly one brace style, and — more usefully — *why*: the invisible semicolon the lexer adds at the end of most lines. That same mechanic explains a whole family of "why won't this compile?" moments you might otherwise hit, like a stray newline in the middle of a statement. And as someone building a lexer, you'll find it neat that this is literally your lexer's job someday: deciding where tokens and statements end.

---

**Read next (primary source):** Effective Go's [Semicolons](https://go.dev/doc/effective_go#semicolons) section (short and clear), and the [Semicolons](https://go.dev/ref/spec#Semicolons) rule in the language spec. Go 101's [Line Break Rules](https://go101.org/article/line-break-rules.html) has more worked examples.

**Ask me anything.** Back to the book whenever you like — the `switch l.ch { case '=': ... }` in `NextToken` is the natural next stop, and it ties right into this (each `case` auto-ends without a `break`). Paste it when ready.

- [1] The lexer inserts a semicolon after a line's final token if it's an identifier, literal, one of `break/continue/fallthrough/return`, or `++ -- ) ] }`. [Go Language Specification, Semicolons](https://go.dev/ref/spec#Semicolons).
- [2] You cannot put the opening brace of a function or control structure on the next line — a semicolon would be inserted before it. [Effective Go, Semicolons](https://go.dev/doc/effective_go#semicolons).
