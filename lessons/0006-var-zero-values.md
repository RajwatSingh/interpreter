*Go · Lesson 6 · Writing an Interpreter in Go*

# Declared, and already valued

*`var tok token.Token` — and the idea of the zero value*

*Contrast with `:=` from [Lesson 1](0001-short-declaration-and-strings.html); uses the `token.Token` struct.*

Your instinct — "declaration without assigning a value" — is *almost* right, and the one correction is the whole lesson. In Go, this line does give `tok` a value. You just didn't write it; Go did.

```
var tok token.Token
 │   │      │
 │   │      └── the type (the Token struct from package token)
 │   └───────── the variable name
 └───────────── the "var" keyword
```

## Go has no uninitialized variables

When you declare a variable with `var` and give no value, Go doesn't leave it empty or full of memory garbage (as C would). It assigns the type's **zero value** — a sensible, ready-to-use default.[1] Every variable in Go starts life with a valid value.[2]

|   |   |
|---|---|
| int, float64 | 0 / 0.0 |
| bool | false |
| string | "" (empty string) |
| pointer, slice, map, interface | nil |
| struct | every field set to *its own* zero value |

## So what is `tok` right after this line?

Recall `token.Token` is a struct of two fields — `Type` (a `TokenType`, which is a string underneath, from Lesson 3) and `Literal` (a `string`). The zero value fills a struct **field by field**,[1] so:

```
var tok token.Token
// tok is now:  token.Token{ Type: "", Literal: "" }
// both fields hold the zero value of string — the empty string
```

It's fully formed and usable immediately — just blank.

## Why write it this way instead of `:=`?

Remember `:=` needs a value on the right to infer the type from. But here the book wants to declare `tok` *now* and fill its fields in *later* — the code that follows sets `tok.Type` and `tok.Literal` based on which character the lexer sees:

```
func (l *Lexer) NextToken() token.Token {
    var tok token.Token          // blank token, ready to fill

    switch l.ch {
    case '=':
        tok.Type    = token.ASSIGN   // fill it in
        tok.Literal = "="
    // ... more cases ...
    }

    return tok                    // hand back the finished token
}
```

> **The rule of thumb:** use `x := value` when you have the value right away. Use `var x Type` when you want the variable to exist first (at its zero value) and be filled in afterward — often across several later lines, like this `switch`.

> **Side note on `token.Token`:** the dot means "the `Token` type from the `token` package." Same pattern as `token.ASSIGN` — *package name*, dot, *the thing inside it*.

## Check yourself

**Q1. `var tok token.Token` gives `tok`…**

- Its type's zero value automatically
- No value until you assign
- A random leftover memory value
- An error at compile time

<details><summary>Answer</summary>

Its type's zero value automatically

</details>

**Q2. Since `Token` has two string fields, its zero value makes…**

- Both string fields become empty
- The whole struct become nil
- A random value per field
- Zero for every numeric field

<details><summary>Answer</summary>

Both string fields become empty

</details>

**Q3. Why use `var tok …` here instead of `:=`?**

- To declare now, fill later
- Because := is not allowed
- To make tok a constant
- Pointers require the var keyword

<details><summary>Answer</summary>

To declare now, fill later

</details>

## The win

You now know Go's two ways to make a variable — `:=` (value now, type inferred) and `var x T` (zero value now, fill later) — and you know that a freshly-declared struct isn't empty but zeroed field-by-field. That "zero value" idea comes back constantly: nil slices you can still append to, counters that start at 0, blank tokens you fill in a switch.

---

**Read next (primary source):** the Tour of Go [Zero values](https://go.dev/tour/basics/12) page, and [Variables](https://go.dev/tour/basics/8) for the `var` forms. The complete table lives at [YourBasic: Default zero values](https://yourbasic.org/golang/default-zero-value/).

**Ask me anything.** The next big one in `NextToken` is the `switch l.ch { case '=': ... }` statement — Go's `switch` has a few pleasant surprises versus other languages. Paste it when you reach it.

- [1] Variables without an initial value get their zero value; struct/array fields are zeroed recursively. [YourBasic Go, Default zero values](https://yourbasic.org/golang/default-zero-value/).
- [2] Every variable in Go has a value; declaring without assigning sets the type's zero value. [Exercism, Zero Values in Go](https://exercism.org/tracks/go/concepts/zero-values).
