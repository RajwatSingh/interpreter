*Go · Lesson 9 · Writing an Interpreter in Go*

# Two ways to return — one hidden trap

*Declare-then-return vs. return-directly, and why the name matters*

*Leans on packages ([Lesson 8](0008-packages.html)) and `:=` ([Lesson 1](0001-short-declaration-and-strings.html)).*

You asked whether these are the same:

```
tok := token.Token{...}     // declare, then...
return tok                  // ...return it
```

```
return token.Token{...}     // return directly
```

Two separate questions are tangled together here. Let's split them.

## Question 1: declare-then-return vs. return-directly

**Same result.** Storing a value in a variable and then returning it produces exactly the same returned value as returning the expression straight away. The compiler treats them the same; pick whichever reads better. Declare first when it helps to name or inspect the value; return directly when it's a one-liner.

```
tok := token.Token{...}; return tok   // ✓
return token.Token{...}                // ✓ — identical result
```

So on that axis, yes — the same. But look again at the *name* in your first version.

## Question 2: the trap in naming it `token`

Your example named the variable `token` — the very same word as the `token` *package*. That collision is the real story. Naming a local variable after a package **shadows** the package: for the rest of that scope, `token` stops meaning the package and starts meaning your variable.[1]

```
token := token.Token{...}   // this LINE is fine (see below)...
// ...but from here on, "token" means your struct value —
// NOT the package. So this would now fail:
tok2 := token.EOF           // ✗ token is a Token value, not the package
```

> **Why the declaration line itself still compiles.** A variable made with `:=` only comes into scope *after* its own declaration finishes. So on that one line, the `token.Token{...}` on the right is evaluated while `token` still means the package. The shadowing kicks in only on the *following* lines.[1] That's what makes this bug sneaky — the line you wrote looks fine; the breakage shows up later.

It's the same hazard as naming a variable `fmt` and then finding `fmt.Println` no longer works.[2] The package is still there — you've just hidden its name.

## Which is why the book writes `tok`

Thorsten Ball names the variable `tok`, not `token`, precisely to sidestep this collision. With a non-clashing name, declare-then-return is perfectly clean:

```
tok := token.Token{...}   // "tok" doesn't shadow anything
return tok                // package "token" still usable below
```

> **One more fix, while we're here.** To build a struct you need *braces*: `token.Token{Type: ..., Literal: ...}` — a composite literal (Lesson 2). `token.Token(...)` with *parentheses* means something different (a type conversion) and won't assemble a token from fields. So: `{ }` to construct, `( )` to call/convert.

## Check yourself

**Q1. Do `x := expr; return x` and `return expr` return the same value?**

- Yes, the returned value matches
- No, they behave quite differently
- Only inside the main package
- Never, Go forbids one form

<details><summary>Answer</summary>

Yes, the returned value matches

</details>

**Q2. What happens if you name a variable `token`?**

- It shadows the token package
- It renames the whole package
- Nothing at all changes here
- Go automatically picks a prefix

<details><summary>Answer</summary>

It shadows the token package

</details>

**Q3. Why does the book name it `tok`?**

- To avoid shadowing the package
- Because tok is always faster
- Long names are not allowed
- The compiler requires short names

<details><summary>Answer</summary>

To avoid shadowing the package

</details>

## The win

Two takeaways you'll use constantly: declare-then-return and return-directly are interchangeable — a style choice, not a behavior change. But never name a variable after a package (or type, or the `fmt` you rely on), because `:=` will quietly shadow it for the rest of the scope. When in doubt, a short distinct name like `tok` keeps you safe.

---

**Read next (primary source):** the Go spec on [Declarations and scope](https://go.dev/ref/spec#Declarations_and_scope) (it states exactly when a `:=` variable enters scope). For the practical side, [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments#variable-names) covers naming.

**Ask me anything.** You're deep in `NextToken` now — the `switch l.ch { ... }` and the `newToken(...)` helper are the next pieces, and both are close by. Paste whatever you hit.

- [1] Using `:=` creates a new variable that shadows an outer name; its scope begins after the declaration, so the right-hand side still sees the outer (package) name. [Go Variable Shadowing and How It Happens](https://medium.com/@AlexanderObregon/go-variable-shadowing-and-how-it-happens-bbfdd00483e7).
- [2] Shadowing a package name (e.g. a variable called `fmt`) makes that package's members unreachable in scope. [Variable Scoping In Go](https://dev.to/robogeek95/go-variable-scope-16ln).
