*Go · Lesson 8 · Writing an Interpreter in Go*

# What a package actually is

*`package lexer` — and why every file needs one*

*Explains the `token.` prefix from Lessons 2 & 6, and that red underline.*

A **package** is Go's unit for organizing code: a group of `.go` files that live in the *same directory* and get compiled together as one bundle.[1] A rough rule you can lean on: **one folder = one package.**

Your Monkey interpreter is split into several of them — each a folder:

```
monkey/
├── token/
│   └── token.go   ← package token
├── lexer/
│   ├── lexer.go   ← package lexer
│   └── lexer_test.go ← package lexer
└── main.go       ← package main
```

## Why it sits at the top of every file

The first line of Go code in any file *must* be its package clause.[2] It answers the compiler's very first question: "which package does this file belong to?" Files in the same folder all declare the same name, and together they form that one package — code in them can freely see each other's functions and types.[1]

```
package lexer   // this file is part of the "lexer" package

import "monkey/token"

func New(input string) *Lexer { ... }
```

> **This explains your red underline.** Every file in one folder must declare the *same* package. If `lexer.go` says `package lexer` but a neighbouring file in that folder says something else, Go flags the package line — exactly the kind of squiggle you saw.

## Two flavours: `main` vs everything else

There's one special name. `package main` tells Go "build this into a runnable program," and it must contain a `func main()` — the entry point.[3] Every other package (`lexer`, `token`, …) is a *library*: reusable code that other packages import, not run directly.

## The package name is that `token.` prefix

Here's the payoff for something you've seen since Lesson 2. When code in the `lexer` package wants a token constant, it imports the `token` package and reaches in with the package name as a prefix:

```
token.ASSIGN    // the ASSIGN name, from the token package
token.Token     // the Token type,  from the token package
lexer.New(...)  // the New function, from the lexer package
```

The dot means "reach into that package." It also keeps names tidy — two packages can both have a `New` without clashing, because you always say *which* one.[1]

## Capital letters decide what's visible

One elegant rule ties it together: a name is visible to *other* packages only if it starts with a **capital letter**.[2]

```
func New(...) *Lexer   // Capital N → exported → lexer.New works elsewhere
func (l *Lexer) readChar()  // lowercase r → private to the lexer package
```

That's why the book capitalizes `Token`, `New`, and `NextToken` (other packages use them) but leaves `readChar`, `position`, and `ch` lowercase (internal helpers). Capitalization *is* the access control — no `public`/`private` keyword needed.

## Check yourself

**Q1. What is a package in Go?**

- A directory of related files
- A single downloadable zip file
- One function inside a file
- Any third-party remote library only

<details><summary>Answer</summary>

A directory of related files

</details>

**Q2. Why must every file start with `package …`?**

- It declares the file's package
- It imports the standard library
- It runs the main function
- It is purely a comment

<details><summary>Answer</summary>

It declares the file's package

</details>

**Q3. In `token.ASSIGN`, what is `token`?**

- The package it comes from
- A variable holding the value
- The type of the constant
- A function being called here

<details><summary>Answer</summary>

The package it comes from

</details>

## The win

The package clause is no longer mysterious boilerplate: it names the bundle this file joins, all files in a folder share it, `main` is the runnable one, and the name doubles as the `token.` prefix others use to reach your capitalized (exported) names. You can now read the top of any file in the book and know exactly where it sits.

> **One level up:** a group of packages under a `go.mod` file is a *module* (that's the `go mod init monkey` step). Packages organize code *within* a project; the module is the whole project and its import path. More on that when you hit `import`.

---

**Read next (primary source):** the official [How to Write Go Code](https://go.dev/doc/code) walks through packages, modules, and imports together with a runnable example. [Alex Edwards' intro](https://www.alexedwards.net/blog/an-introduction-to-packages-imports-and-modules) is an excellent plain-English companion.

**Ask me anything.** The natural next snippet is the `import` block at the top of `lexer.go` (how `package token` actually gets pulled in), or back to `NextToken`'s `switch`. Paste whichever's next.

- [1] A package is related source files in one directory, compiled together; other packages access exported names via the package-name prefix. [GoTutorial, Go Packages](https://www.gotutorial.org/go-tutorial/go-packages/).
- [2] The first statement in a Go file must be the package clause; capitalized names are exported. [Go, How to Write Go Code](https://go.dev/doc/code).
- [3] `package main` compiles to an executable and must define `func main()`; other packages are libraries. [Understanding Packages and Folder Scope in Go](https://medium.com/@kemaltf_/understanding-packages-and-folder-scope-in-go-cfe331618493).
