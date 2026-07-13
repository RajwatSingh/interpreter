*Go · Lesson 1 · Writing an Interpreter in Go*

# Your first line of Go

*Three ideas hiding in `` input := `=+(){},;` ``*

This exact line opens the very first lexer test in the book. It looks tiny, but it packs three separate pieces of Go. Once you can read it, you can read most variable-setup lines in the whole book.

```
input := `=+(){},;`
└─┬─┘ │  └────┬────┘
  │   │       └── the string data (raw string)
  │   └────────── short declaration operator
  └────────────── the new variable's name
```

## 1 · The `:=` operator

This is Go's *short variable declaration*. It does two jobs at once: it **creates** a new variable and **gives it a value** — and Go figures out the type for you from the value on the right.[1] So `input` becomes a `string` without you ever writing the word "string".

It's shorthand. These two lines mean the same thing:

```
input := `=+(){},;`   // short form — type inferred
var input = `=+(){},;` // long form — same result
```

> **One rule to remember:** `:=` only works *inside a function*. At the top level of a file (package scope) you must use `var`, `const`, or `func` instead.[1] That's why you'll see `:=` everywhere inside the book's test functions, but never floating at the top of a file.

**Q1. What does `input := "text"` do?**

- Declares a variable, inferring type
- Requires an explicitly stated type
- Only works at package level
- Creates a constant, not variable

<details><summary>Answer</summary>

Declares a variable, inferring type

</details>

## 2 · The backticks `` ` ` ``

Go has two ways to write a string. The book uses both, and mixing them up causes real confusion later.

```
"=+(){},;"   // double quotes → interpreted string
`=+(){},;`   // backticks     → raw string
```

In a **raw string** (backticks), every character is taken literally — backslashes have no special meaning, and the text can even span multiple lines.[2] In an **interpreted string** (double quotes), escape sequences are processed, so `\n` becomes a real newline and `\t` a tab.[2]

The difference in one example:

```
"a\nb"   // two lines: a, then b  (\n is a newline)
`a\nb`   // four characters: a \ n b  (literal)
```

> **Why the book uses backticks here:** the test input is a blob of raw source code full of symbols. Backticks let the author drop those symbols in verbatim without worrying whether any of them mean something special to Go. For multi-line program snippets later in the book, backticks also let the code span several lines cleanly.

**Q2. Inside a backtick (raw) string, what is true?**

- Backslash escapes are not processed
- Backslash escapes become newlines automatically
- The string cannot span lines
- Only single characters are allowed

<details><summary>Answer</summary>

Backslash escapes are not processed

</details>

## 3 · What this line means in the book

Put together: `input` is a string holding the little chunk of "source code" that the lexer is about to read one character at a time and turn into tokens — `=` becomes an *ASSIGN* token, `+` a *PLUS*, `(` an *LPAREN*, and so on. The whole first chapter is about writing the code that walks across this string.

**Q3. In the test, what is `input`?**

- The source code being tokenized
- The list of finished tokens
- A function that reads files
- The name of the lexer

<details><summary>Answer</summary>

The source code being tokenized

</details>

## The win

You can now read any `name := value` line in the book — you know it's declaring a new variable with an inferred type — and you can tell a raw string from an interpreted one at a glance. That covers a huge share of the setup lines you'll meet in Chapter 1.

---

**Read next (primary source):** the “Basics → Variables” and “Constants” pages of the official [Tour of Go](https://go.dev/tour/basics/8) — short, runnable, and shows `:=` in context.

**Ask me anything.** I'm your teacher for this book — if a piece of a later snippet is unclear, or you want to know *why* Go does something a certain way, just paste it in. No question is too small.

- [1] Go Language Specification, “Short variable declarations may appear only inside functions.” [go.dev/ref/spec](https://go.dev/ref/spec#Short_variable_declarations)
- [2] Go Language Specification, on raw string literals: backslashes have no special meaning and the string may contain newlines. [go.dev/ref/spec](https://go.dev/ref/spec#String_literals)
