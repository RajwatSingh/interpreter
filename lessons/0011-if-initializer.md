*Go · Lesson 11 · Writing an Interpreter in Go*

# The `if` that declares first

*`if tok, ok := keywords[ident]; ok { }` — statement, then test*

*Puts the comma-ok lookup from [Lesson 10](0010-maps.html) to work. This is the book's `LookupIdent`.*

Go's `if` can do something C's can't: run a short **statement** before it tests its condition. The two are separated by a semicolon:

```
if  tok, ok := keywords[ident] ;  ok  {
    └─────────┬─────────────┘    └┬┘
       the init statement     the condition
       (runs first)           (tested next)
```

## How it reads, left to right

The initializer runs, then the condition is evaluated with the results in hand:[1]

1. `tok, ok := keywords[ident]` — look `ident` up in the keywords map (comma-ok form from Lesson 10). `tok` gets the value, `ok` gets true/false for "was it there?"
2. `ok` — the condition. If the key was found, `ok` is true and the body runs.

So the whole thing says: "if `ident` is one of our keywords, then…". In the book that body returns the keyword's token type:

```
func LookupIdent(ident string) TokenType {
    if tok, ok := keywords[ident]; ok {
        return tok        // it's a keyword → return FUNCTION, LET, etc.
    }
    return IDENT          // otherwise → it's a user-named identifier
}
```

## Why bundle the statement into the `if`?

Because it keeps `tok` and `ok` on a short leash. Variables declared in the initializer are **scoped to the if** (and any `else` / `else if` attached to it) — they don't leak into the rest of the function.[2]

```
if tok, ok := keywords[ident]; ok {
    return tok            // tok, ok visible here
}
// tok, ok do NOT exist here — the compiler would reject them
```

> **Why that's good:** `tok` and `ok` are throwaways — needed only to make this one decision. Scoping them to the `if` means they can't be misused later and don't clutter the function. This is the standard Go pairing: a comma-ok (or error-returning) call in the initializer, the boolean/error in the condition. You'll see `if err := doThing(); err != nil { … }` everywhere for the same reason.

## One semicolon you actually type

Note the `;` between the statement and the condition — you write this one by hand. It's the separator the syntax requires,[1] unlike the invisible line-ending semicolons the lexer inserts for you (Lesson 7). It's the same separator you'd see in a `for` loop's header.

## Check yourself

**Q1. In `if tok, ok := keywords[ident]; ok {`, what runs first?**

- The lookup, then the condition
- The condition, then the lookup
- The body, then the lookup
- Nothing until ok is true

<details><summary>Answer</summary>

The lookup, then the condition

</details>

**Q2. Where can `tok` and `ok` be used?**

- Only inside the if/else blocks
- Anywhere in the whole function
- Across the entire token package
- Nowhere, they are discarded immediately

<details><summary>Answer</summary>

Only inside the if/else blocks

</details>

**Q3. The `;` after the lookup is…**

- Written by you, separating init
- Inserted automatically by the lexer
- An optional, ignorable style choice
- A mistake that breaks compilation

<details><summary>Answer</summary>

Written by you, separating init

</details>

## The win

You can now read `if init; cond { }` as "run *init*, then test *cond*, with *init*'s variables scoped to the `if` and its `else`." Combined with comma-ok, it's the idiomatic way to look something up and branch on whether it was found — and it's the same shape you'll meet constantly in Go error handling. With this, you've read all of `LookupIdent`.

---

**Read next (primary source):** the Tour of Go [If with a short statement](https://go.dev/tour/flowcontrol/6) page, and [If and else](https://go.dev/tour/flowcontrol/7). [YourBasic's if-else patterns](https://yourbasic.org/golang/if-else-statement/) collects the common shapes.

**Ask me anything.** You've now got the whole lexer's supporting cast. Great next stops: the big `switch l.ch { … }` in `NextToken`, or the `for` loops inside helpers like `readIdentifier`. Paste whatever's next.

- [1] The `if` may be preceded by a simple statement, separated from the condition by a semicolon, executed before the condition. [YourBasic Go, if-else](https://yourbasic.org/golang/if-else-statement/).
- [2] Variables from the initializer are limited to the scope of the `if` and its `else`/`else if` blocks. [Scalent, Golang if else](https://www.scalent.io/golang/golang-if-else-statement/).
