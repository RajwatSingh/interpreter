*Go · Lesson 3 · Writing an Interpreter in Go*

# Making a type of your own

*`type TokenType string` — a new type, not just a nickname*

*Follows on from [Lesson 2](0002-structs-slices-table-tests.html), where you saw `expectedType token.TokenType`.*

You've already met `TokenType` — it was the type of the `expectedType` field in the test table. This line is where it's born:

```
type TokenType string
 │      │        │
 │      │        └── the underlying type: an existing type to build on
 │      └─────────── the new type's name
 └────────────────── the "type" keyword: "I'm declaring a type"
```

## The shape: `type Name Underlying`

This is a **type definition**. The pattern is always `type`, then a name you invent, then an existing type to base it on:[1]

```
type TokenType string   // a new type "TokenType", built on string
type Celsius float64    // a new type "Celsius", built on float64
type UserID int         // a new type "UserID", built on int
```

So `TokenType` is a **brand-new, distinct type** whose *underlying type* is `string`.[1] Under the hood its values are just strings — but to Go's type system, `TokenType` and `string` are two different types.

## "Distinct" is the key word

This is the part that matters. A value of type `TokenType` won't silently slot into a place that wants a plain `string`, and vice versa — the compiler keeps them apart on purpose:[2]

```
var tt TokenType = "="   // fine
var s  string    = "="

s = tt   // ✗ compile error: tt is a TokenType, not a string
s = string(tt)   // ✓ ok — explicit conversion spells out the intent
```

> **Not to be confused with an alias.** If the book had written `type TokenType = string` (note the `=`), that would be a *type alias* — just a second name for `string`, fully interchangeable, no new type at all.[3] The book leaves out the `=`, so it's a real new type. That one missing character is the whole difference.

## Why bother? It's still just a string

Two reasons, both about writing clearer, safer code:

**1 · Meaning.** A field typed `expectedType TokenType` tells the reader "this holds a token category," not "this holds some arbitrary text." The type name documents intent.

**2 · Safety.** Because `TokenType` is distinct, you can't accidentally pass a random string where a token type is expected without Go stopping you. In a lexer that juggles lots of strings, that guardrail is genuinely useful.[2]

In the book, the token categories are then declared as `TokenType` values:

```
type TokenType string

const (
    ASSIGN = "="
    PLUS   = "+"
    LPAREN = "("
    // ... etc ...
)
```

So when a test row says `{token.ASSIGN, "="}`, that first element is a `TokenType` — which is exactly what the `expectedType TokenType` field is waiting to receive. The pieces from Lesson 2 and Lesson 3 lock together.

## Check yourself

**Q1. `type TokenType string` creates…**

- A new, distinct named type
- Just another name for string
- A variable holding some text
- A function returning a string

<details><summary>Answer</summary>

A new, distinct named type

</details>

**Q2. What is `TokenType`'s underlying type?**

- It is a string underneath
- It has no underlying type
- It is an integer underneath
- It depends on each value

<details><summary>Answer</summary>

It is a string underneath

</details>

**Q3. Why give token categories their own type?**

- For clarity and type safety
- To make the program faster
- Because strings are not allowed
- To save computer memory space

<details><summary>Answer</summary>

For clarity and type safety

</details>

## The win

Whenever you see `type Something Underlying` in the book — and you'll see several — you now read it as "a new named type, built on that underlying type, kept distinct by the compiler." The very next one is likely `type Token struct { … }`, which uses the exact same `type Name …` shape, just with a struct instead of `string`.

---

**Read next (primary source):** the Go spec section on [Type definitions](https://go.dev/ref/spec#Type_definitions), and the Tour of Go page on [type conversions](https://go.dev/tour/basics/11) (for the `string(tt)` move above).

**Ask me anything.** Good next snippet: `type Token struct { Type TokenType; Literal string }`, or the `const ( … )` block that defines the token names — either one builds directly on this.

- [1] A type definition creates a new defined type sharing the source type's underlying type. [Go 101, Type System Overview](https://go101.org/article/type-system-overview.html).
- [2] The new type is distinct; assigning between it and its source needs explicit conversion. [Perfects.Engineering, Type Alias vs New Types](https://perfects.engineering/blog/go_alias_vs_new_types/).
- [3] An alias (`type T1 = T2`) introduces no new type — just an alternate spelling. [YourBasic Go, Type alias explained](https://yourbasic.org/golang/type-alias/).
