*Go · Lesson 5 · Writing an Interpreter in Go*

# The `&` that makes a pointer

*`l := &Lexer{...}` — building a struct and pointing at it*

*Pays off [Lesson 4](0004-methods-pointer-receivers.html) (pointer receivers). Recognise `:=` from Lesson 1 and `{...}` from Lesson 2.*

Three pieces, two of them already familiar:

```
l := &Lexer{input: input}
│  │  │  └──────┬───────┘
│  │  │        └── composite literal — build a Lexer  (Lesson 2)
│  │  └─────────── the NEW piece: &, the address-of operator
│  └────────────── short declaration :=                (Lesson 1)
└───────────────── the new variable l
```

## What a pointer is, in one breath

A value in Go lives somewhere in memory, at an address. A **pointer** is a value that holds that address — it doesn't contain the data, it tells you *where* the data is.[1] Two operators go with it:

```
x := 20
p := &x      // & = "address of x"    → p is a pointer to x
*p           // * = "value at p"      → back to 20
```

So `&` takes a value and gives you a pointer *to* it. Its type gains a star: the address of a `Lexer` has type `*Lexer`.[1]

## Putting `&` in front of a struct literal

You *could* build the lexer in two steps — make the value, then take its address:

```
tmp := Lexer{input: input}   // a Lexer value
l := &tmp                    // a pointer to it, type *Lexer
```

But Go lets you do both at once by writing `&` directly before the literal.[2] That's the idiom in the book — no throwaway variable:

```
l := &Lexer{input: input}    // build a Lexer AND take its address
                             // l has type *Lexer
```

> **Value vs. pointer, one star apart:** `Lexer{...}` → a `Lexer` *value* (copyable). `&Lexer{...}` → a `*Lexer` *pointer* to a Lexer.[3] The `&` is the whole difference.

## Why the constructor wants a pointer

Remember from Lesson 4: the lexer's methods have *pointer* receivers — `func (l *Lexer) readChar()` — because they mutate the lexer as it walks the input. For those methods to all update *one shared lexer*, you need a pointer to hand around. So `New` builds exactly that:

```
func New(input string) *Lexer {
    l := &Lexer{input: input}   // a *Lexer
    l.readChar()                // prime the first character
    return l                    // hand back the pointer
}
```

The pieces snap together: the constructor returns `*Lexer`, the methods receive `*Lexer`, and everyone shares the same lexer in memory.

> **Handy surprise:** even though `l` is a pointer, you still write `l.input` and `l.ch` — *not* `(*l).input`. Go automatically dereferences a struct pointer when you use the dot, so a `*Lexer` feels just like a plain `Lexer` to use.[3]

## Check yourself

**Q1. What does `&` do in `&Lexer{...}`?**

- Gives a pointer to it
- Copies the whole struct value
- Deletes the struct from memory
- Renames the Lexer type here

<details><summary>Answer</summary>

Gives a pointer to it

</details>

**Q2. In `l := &Lexer{...}`, the type of `l` is…**

- A pointer of type *Lexer
- A plain Lexer value copy
- A string holding the input
- A slice of Lexer structs

<details><summary>Answer</summary>

A pointer of type *Lexer

</details>

**Q3. Why does `New` build a pointer?**

- So methods share one lexer
- Because pointers cannot be copied
- To make a read-only lexer
- Pointers always run much faster

<details><summary>Answer</summary>

So methods share one lexer

</details>

## The win

You can now read `&Lexer{...}` as "make a Lexer and hand me a pointer to it," and you understand *why* the book does it: so the pointer-receiver methods all operate on one shared lexer. The same `&Thing{...}` pattern shows up for the parser, AST nodes, and more — you'll recognise it every time now.

---

**Read next (primary source):** the Tour of Go [Pointers](https://go.dev/tour/moretypes/1) page, then [Struct pointers](https://go.dev/tour/moretypes/4) (which shows the automatic dot-dereference).

**Ask me anything.** Natural next snippet: the `Lexer` struct definition (the fields `input`, `position`, `ch` that this pointer carries), or the `if l.readPosition >= len(l.input)` logic inside `readChar`. Paste whatever's next.

- [1] A pointer stores a memory address; `&` is the address-of operator, `*` dereferences. [KodeKloud, Address & Dereference](https://notes.kodekloud.com/docs/Golang/Pointers/Address-and-Dereference-Operator/page).
- [2] Go permits taking the address of a composite literal directly, e.g. `&T{...}`. [golang-nuts discussion](https://groups.google.com/g/golang-nuts/c/GDXFDJgKKSs).
- [3] `T{}` makes a value, `&T{}` a pointer; Go auto-dereferences struct pointers on field access (`u.Name` = `(*u).Name`). [GeeksforGeeks, Pointer to a Struct](https://www.geeksforgeeks.org/pointer-to-a-struct-in-golang/).
