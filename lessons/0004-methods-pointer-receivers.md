*Go · Lesson 4 · Writing an Interpreter in Go*

# Methods and the little `*`

*`func (l *Lexer) readChar()` — attaching behavior to a type*

*Builds on the `type` and `struct` ideas from Lessons 2–3.*

Go has no classes. Instead, you write a plain function and *attach* it to a type by slipping an extra parameter in front of the name. That extra parameter is the whole story here:

```
func (l *Lexer) readChar() {
     └───┬────┘  └───┬───┘
         │           └── method name
         └────────────── the RECEIVER: what this method is attached to
```

## 1 · The receiver makes it a *method*

A method is just a function with one special extra parameter — the **receiver** — written in parentheses *before* the method name.[1] That receiver is what binds the function to a type. Because of `(l *Lexer)`, you don't call this as `readChar(l)`; you call it *on* a lexer:

```
l.readChar()   // run readChar "on" the lexer l
```

Inside the body, `l` refers to the specific lexer it was called on — it's Go's version of `this` or `self`, except Go makes you name it explicitly, and the convention is a short lowercase letter, not the word `this`.[1]

## 2 · The `*` is the important part

The receiver type is `*Lexer`, not `Lexer`. That star makes it a **pointer receiver**, and it changes everything about what the method can do.

|   |   |
|---|---|
| `(l Lexer)`<br>value receiver | Method gets a **copy**. Any changes it makes are thrown away when it returns.[2] |
| `(l *Lexer)`<br>pointer receiver | Method works on the **original** lexer in memory. Changes *stick*.[2] |

The difference in miniature:

```
func (l Lexer)  bad()  { l.ch = 'x' }   // copy — real lexer unchanged
func (l *Lexer) good() { l.ch = 'x' }   // original — real lexer updated
```

## 3 · Why `readChar` *must* be a pointer

The whole job of `readChar` is to advance the lexer one character through the input — it updates fields like `position`, `readPosition`, and `ch`. Those updates have to persist between calls, or the lexer would never move forward.

> **Picture the bug if it were a value receiver.** Each `l.readChar()` would tick a throwaway copy forward, then discard it. The real lexer would sit frozen at character zero forever — an infinite loop. The `*` is what lets progress accumulate on the actual lexer.

## 4 · A note on the receiver name

Go idiom keeps the receiver name short — here just `l` — and asks you to use the *same* receiver style across all of a type's methods.[3] So every method on the lexer will read `func (l *Lexer) …`. Once you've seen one, the rest look identical.

## Check yourself

**Q1. What is `(l *Lexer)` called?**

- The receiver of the method
- The return type declared here
- A parameter passed by callers
- The name of the package

<details><summary>Answer</summary>

The receiver of the method

</details>

**Q2. The `*` in `*Lexer` means the method…**

- Works on the original Lexer
- Works on a copied Lexer
- Returns a pointer to Lexer
- Cannot access any Lexer fields

<details><summary>Answer</summary>

Works on the original Lexer

</details>

**Q3. Why must `readChar` use a pointer receiver?**

- It changes the lexer's state
- It only reads, never writes
- Pointers are always more idiomatic
- The method returns a value

<details><summary>Answer</summary>

It changes the lexer's state

</details>

## The win

You can now read any `func (x *T) name(...)` as: "a method called `name`, attached to type `T`, that can modify the real `T` it's called on." Nearly every method in the book's lexer and parser uses exactly this shape — so this one pattern unlocks a huge amount of upcoming code.

---

**Read next (primary source):** the Tour of Go pages on [Methods](https://go.dev/tour/methods/1) and [Pointer receivers](https://go.dev/tour/methods/4) — both short and runnable. The [Go FAQ on value vs pointer receivers](https://go.dev/doc/faq#methods_on_values_or_pointers) is the canonical word.

**Ask me anything.** Natural next snippets: the `Lexer` struct definition (the fields `readChar` mutates), or your first look at `if` / `for` inside a method body. Paste whatever you hit.

- [1] A method is a function with a receiver argument; the receiver is like `this`/`self`, named explicitly. [Leapcell, Go Methods](https://leapcell.io/blog/unveiling-go-methods-value-vs-pointer-receivers-explained).
- [2] Value receiver operates on a copy (changes local); pointer receiver operates on the original (changes stick). [DEV, Value vs Pointer Receivers](https://dev.to/shivamjha2436/value-receivers-vs-pointer-receivers-in-go-a-practical-explanation-57j3).
- [3] Idiom: keep receiver names short and consistent across a type's methods. [Go FAQ](https://go.dev/doc/faq#methods_on_values_or_pointers).
