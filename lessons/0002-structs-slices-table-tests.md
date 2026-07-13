*Go · Lesson 2 · Writing an Interpreter in Go*

# The table-driven test

*Reading `[]struct{…}{…}` — the pattern behind every test in the book*

*Builds on [Lesson 1 (:= and strings)](0001-short-declaration-and-strings.html).*

First, the real shape. Your transcription had a few slips — Go puts *no commas* between struct fields, and each row is wrapped in its own `{ }`. Here's the actual book code:

```
tests := []struct {
    expectedType    token.TokenType
    expectedLiteral string
}{
    {token.ASSIGN, "="},
    {token.PLUS, "+"},
    {token.LPAREN, "("},
    {token.RPAREN, ")"},
    // ... one row per expected token ...
    {token.EOF, ""},
}

l := New(input)
```

That's four Go concepts stacked in one expression. Let's peel them apart from the inside out.

## 1 · A `struct` groups named fields

A struct is a bundle of named values — like a row in a table, or a record. Each field is written as **name first, type second**:[1]

```
struct {
    expectedType    token.TokenType  // field "expectedType" of type token.TokenType
    expectedLiteral string           // field "expectedLiteral" of type string
}
```

> **Name-then-type trips up everyone.** If you've seen C or Java, it's backwards from what you expect (`int x` there becomes `x int` here). Same order as the `input string` you'd see in function parameters. And notice: **no commas** between fields — a newline ends each one.

## 2 · `[]T` is a slice — a growable list

Putting `[]` in front of a type means "a slice of these": an ordered, resizable list.[2] So `[]string` is a list of strings, and here `[]struct{…}` is a list of those two-field records.

## 3 · The two fused together

The book never gives this struct a name — it defines the type *inline* (an "anonymous struct") right where it's needed, because it's only used in this one test.[3] Read it in two halves:

```
tests := []struct {         ┐ the TYPE:
    expectedType    token.TokenType   │ "a slice of records,
    expectedLiteral string            │  each with these 2 fields"
}{                          ┘
    {token.ASSIGN, "="},    ┐ the VALUE:
    {token.PLUS, "+"},      │ the actual rows that
    ...                     │ fill the slice
}                           ┘
```

The `[]struct{ … }` part is the type. The `{ …rows… }` part right after it is a **composite literal** — Go's syntax for building a value by listing its contents inside braces.

## 4 · Each row fills fields *by position*

A row like `{token.ASSIGN, "="}` has no field names, so Go matches the values to the fields **in the order they were declared**.[4] First value → first field, second value → second field:

```
{token.ASSIGN, "="}
 └────┬────┘  └┬┘
      │        └── expectedLiteral  (the string,  2nd field)
      └─────────── expectedType     (the token,   1st field)
```

> **Two ways to fill a struct.** The book uses the compact positional form. The other form names each field — `{expectedType: token.ASSIGN, expectedLiteral: "="}` — and can then appear in any order. With the positional form you *must* list every field in declared order.[4]

## 5 · `l := New(input)`

Nothing new here, which is the point — you can already read it. `:=` declares a new variable `l` (from Lesson 1); `New(input)` calls a function named `New`, passing `input` to it. In the book, `New` is the lexer's constructor: it returns a fresh lexer positioned at the start of your source string, and `l` holds it.

## Check yourself

**Q1. In `expectedLiteral string`, which comes first?**

- Name comes first, type second
- Type comes first, name second
- They must match exactly here
- Order does not matter here

<details><summary>Answer</summary>

Name comes first, type second

</details>

**Q2. What does `[]struct{…}` describe?**

- A slice of anonymous structs
- A single struct named slice
- A map of string keys
- A function returning many values

<details><summary>Answer</summary>

A slice of anonymous structs

</details>

**Q3. In `{token.ASSIGN, "="}`, the values are matched…**

- In the declared field order
- In any convenient random order
- Labeled with their field names
- Wrapped inside another struct literal

<details><summary>Answer</summary>

In the declared field order

</details>

## The win

You can now read the setup of any test in the book: a `tests` table is a slice of little records, each record pairing an input with what you expect to come out. When you later see `for _, tt := range tests`, it's just walking that table row by row — we'll cover `range` when you hit it.

---

**Read next (primary source):** the [Tour of Go — Structs](https://go.dev/tour/moretypes/2) and [Slices](https://go.dev/tour/moretypes/7) pages. For the pattern itself, Dave Cheney's [“Prefer table driven tests”](https://dave.cheney.net/2019/05/07/prefer-table-driven-tests) is the canonical write-up.

**Ask me anything.** Next natural snippet is the `for _, tt := range tests` loop, or the `token.Token` struct definition itself — paste whichever you hit first and I'll break it down.

- [1] A struct field is “composed of a name and a type.” Go 101, [Structs in Go](https://go101.org/article/struct.html).
- [2] Slices: variable-length sequences of one element type. [Tour of Go](https://go.dev/tour/moretypes/7).
- [3] Anonymous struct in a slice literal — you needn't repeat the type per element. [Willem Schots, Anonymous structs in Go](https://www.willem.dev/articles/anonymous-structs/).
- [4] A keyless element list must give every field in declared order; keyed literals may reorder. [Go Language Specification](https://go.dev/ref/spec#Composite_literals).
