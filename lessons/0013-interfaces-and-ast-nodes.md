*Go · Lesson 13 · Writing an Interpreter in Go*

# Interfaces, or how one slice holds many kinds of thing

*`type Node interface { TokenLiteral() string }` — contracts instead of classes*

*This is the `ast` package — the first file of Chapter 2. Builds on structs (Lesson 2), defined types (Lesson 3), and methods (Lesson 4).*

A parser produces a **tree**, and a tree has many kinds of node: `let` statements, `return` statements, integers, identifiers, `if` expressions. They are all different structs with different fields. Yet the parser wants to keep them in one slice and the evaluator wants to walk them with one function. What type could that slice possibly have?

Go's answer is the **interface**:

```
type Node interface {
     └─┬┘ └───┬───┘
       │      └── the keyword: "a list of methods follows"
       └───────── the name of the contract

    TokenLiteral() string   ← the one method any Node must have
}
```

## 1 · An interface is a list of methods, not a list of fields

A `struct` says *what a value contains*. An `interface` says *what a value can do*.[1] It holds no data of its own — only method signatures (name, parameters, return type) with no bodies:

```
type Node interface {
    TokenLiteral() string        // no body, no braces — just the signature
}
```

Read it as a **contract**: "anything calling itself a `Node` must offer a method `TokenLiteral()` that returns a `string`." Nothing more. It doesn't say what fields you have or how you compute that string.

## 2 · Nobody declares that they implement it

This is the part that surprises people coming from Java or C#. There is no `implements` keyword. A type satisfies an interface **automatically**, the moment it happens to have the right methods.[2]

```
type LetStatement struct {                       // a plain struct...
    Token token.Token
    Name  *Identifier
    Value Expression
}

func (ls *LetStatement) TokenLiteral() string {  // ...that happens to have this method
    return ls.Token.Literal
}
```

That's it. `*LetStatement` is now a `Node`. The file never mentions `Node`, and the two could even live in different packages. The compiler checks the match at the moment you try to *use* one as the other.

> **Why implicit?** Because it lets you write an interface *after* the types exist — even for types you don't own. You can define `type Stringer interface { String() string }` today and every type in the standard library that already has a `String()` method silently satisfies it. Contracts get discovered, not declared up front.

## 3 · What that buys you: one type, many concretes

Now an interface name can be used anywhere a type can — as a variable, a field, a parameter, a slice element:

```
type Program struct {
    Statements []Statement       // a slice of "anything that is a Statement"
}
```

Each slot in that slice holds a *different* concrete struct — a `*LetStatement` here, a `*ReturnStatement` there — but the slice has one static type. And you can call the contract's methods on any element without knowing or caring which it is:

```
for _, stmt := range program.Statements {
    fmt.Println(stmt.TokenLiteral())   // works for every kind of statement
}
```

Under the hood, an interface value is a pair: **the concrete type** it currently holds, and **the value** itself.[1] When you call `stmt.TokenLiteral()`, Go looks at the type half of the pair and dispatches to that type's method.

## 4 · Interfaces embed other interfaces

The book's `ast` package defines three interfaces, and two of them are built out of the first:

```
type Node interface {
    TokenLiteral() string
}

type Statement interface {
    Node                  ← embedded: pulls in TokenLiteral() string
    statementNode()
}

type Expression interface {
    Node                  ← same
    expressionNode()
}
```

Writing `Node` on a line by itself inside another interface **embeds** it: `Statement` now requires *everything `Node` requires*, plus `statementNode()`.[3] It's copy-paste without the copy-paste. So every `Statement` is automatically also usable as a `Node` — which is why `Program.Statements` can be walked by code that only knows about `Node`.

## 5 · The strange empty methods

`statementNode()` takes nothing, returns nothing, and its implementations do nothing:

```
func (ls *LetStatement) statementNode() {}
```

It looks pointless. It isn't — it's a **marker**. Remember that satisfaction is implicit: without it, `Statement` and `Expression` would have identical method sets (just `TokenLiteral()`), so every statement would silently count as an expression and vice versa. The compiler would happily let you put a `*LetStatement` where an `Expression` belongs.

The empty method breaks the tie. Only types that opt in by writing `statementNode()` count as statements. Note the **lowercase name** — that makes it unexported (Lesson 8), so only the `ast` package can implement these interfaces at all.

## 6 · The pointer-receiver trap

Look carefully at which type satisfies the interface:

```
func (ls *LetStatement) TokenLiteral() string { ... }   // receiver is *LetStatement
```

Because the receiver has a `*`, the method belongs to **`*LetStatement`**, not to `LetStatement`. So:

|   |   |
|---|---|
| `var n Node = &LetStatement{}` | ✅ compiles — `*LetStatement` has the method |
| `var n Node = LetStatement{}` | ❌ *does not implement Node* — the value type doesn't have it |

This is why the parser builds nodes with `&ast.LetStatement{...}` everywhere. If you ever see `X does not implement Y (method Z has pointer receiver)`, this is the whole bug: add the `&`.

## 7 · Getting the concrete type back out

An interface hides the specific type — but tests need it back. Say you want to check the `Name` field, which only `*LetStatement` has. A **type assertion** unwraps it:

```
stmt, ok := s.(*ast.LetStatement)
└─┬─┘  └┬┘   └┬┘  └──────┬──────┘
  │     │     │          └── the concrete type you're hoping for
  │     │     └───────────── the interface value
  │     └─────────────────── true if the guess was right
  └───────────────────────── the unwrapped *ast.LetStatement
```

```
if !ok {
    t.Errorf("s not *ast.LetStatement. got=%T", s)
    return false
}
stmt.Name.Value   // now legal — we're back to the concrete struct
```

Same comma-ok shape as the map lookup from Lesson 10. Use the two-value form: the one-value form `s.(*ast.LetStatement)` panics on a wrong guess. (`%T` in the error prints the concrete type held by the interface — perfect for this message.)

## Check yourself

**Q1. What does an interface declaration contain?**

- Method signatures with no bodies
- Fields, like a struct
- Method bodies with implementations
- A list of types that implement it

<details><summary>Answer</summary>

Method signatures with no bodies

</details>

**Q2. How does `*LetStatement` become a `Node`?**

- By having the methods `Node` requires
- By writing `implements Node`
- By embedding `Node` in the struct
- By being registered with the ast package

<details><summary>Answer</summary>

By having the methods `Node` requires — satisfaction is implicit

</details>

**Q3. Why does `Statement` have the empty method `statementNode()`?**

- To distinguish it from `Expression`
- Because Go requires two methods minimum
- It runs setup when a statement is built
- To make the struct larger in memory

<details><summary>Answer</summary>

To distinguish it from `Expression` — without it their method sets would be identical

</details>

**Q4. `TokenLiteral()` has receiver `(ls *LetStatement)`. Which satisfies `Node`?**

- `*LetStatement` only
- `LetStatement` only
- Both equally
- Neither, until you declare it

<details><summary>Answer</summary>

`*LetStatement` only — hence `&ast.LetStatement{}` everywhere in the parser

</details>

**Q5. What does `stmt, ok := s.(*ast.LetStatement)` do?**

- Asserts the interface holds that concrete type
- Converts any node into a LetStatement
- Declares a new interface
- Calls the LetStatement constructor

<details><summary>Answer</summary>

Asserts the interface holds that concrete type — `ok` reports whether the guess was right

</details>

## The win

You can now read the whole `ast` package. An interface is a **contract of methods**; any type with those methods satisfies it silently, so `[]Statement` can hold a dozen unrelated structs and still be walked by one loop. Embedding (`Node` inside `Statement`) composes contracts, empty marker methods keep two look-alike contracts apart, pointer receivers mean the `&` matters, and a type assertion gets you back to the concrete struct when you need its fields. That's the entire type-system foundation of the parser you're about to write — every node in the tree is one of these three interfaces wearing a struct.

---

**Read next (primary source):** the Tour of Go run from [Interfaces](https://go.dev/tour/methods/9) through [Type assertions](https://go.dev/tour/methods/15) — six short runnable pages covering implicit satisfaction, interface values, and assertions. Then [Effective Go on interfaces](https://go.dev/doc/effective_go#interfaces) for the idiom.

**Ask me anything.** Natural next snippets from Chapter 2: `func (p *Parser) parseLetStatement() *ast.LetStatement` (constructors returning pointers), the `prefixParseFn`/`infixParseFn` **function types stored in maps**, or `iota` when the precedence constants show up. Paste whatever you hit.

- [1] An interface type is a set of method signatures; an interface value holds a (value, concrete type) pair. [Tour of Go, Interfaces](https://go.dev/tour/methods/9).
- [2] A type implements an interface simply by implementing its methods — there is no "implements" declaration. [Tour of Go, Interfaces are implemented implicitly](https://go.dev/tour/methods/10).
- [3] An interface may embed another interface, adding all of its methods to its own method set. [Go Language Specification, Interface types](https://go.dev/ref/spec#Interface_types).
