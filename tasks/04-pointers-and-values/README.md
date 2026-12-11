# 04 — Pointers and values

Know when Go copies something and when it shares it, and choose between a value and a pointer on
purpose, not by guessing.

|            |                                                     |
| ---------- | --------------------------------------------------- |
| **Level**  | 🟢 Easy                                             |
| **Time**   | About 3 hours, in as many sittings as you like      |
| **Needs**  | The dev container, or Go 1.22+                      |
| **AI**     | ❌ **None** for this task. Docs and Google are fine |

## How it works

Work through the parts **in order**. Each one has:

- a ✅ **good** example that runs (`example.go`)
- a ❌ **bad** one in the README, and **why** the good one is better
- a **✏️ YOUR TURN** exercise. Most are a real bug: you write the test that catches it, then fix it

| Part | You'll learn |
| --- | --- |
| [1 — Go copies values](part-1-copies/) | Why changing a parameter doesn't change the caller's value, and the two ways to fix it |
| [2 — When to use a pointer](part-2-when-to-use-a-pointer/) | The reasons to use one, the reasons not to, and `nil` for "not set" |
| [3 — Pointer receivers](part-3-pointer-receivers/) | `(policy *Policy)` vs `(policy Policy)`, and keeping them consistent |
| [4 — Gotchas](part-4-gotchas/) | `range` copies, slices and maps that are shared, and `nil` pointers |
| [5 — Put it together](part-5-put-it-together/) | Find a bug that pays dentists twice, clean up the pointers, review AI-written code |

## Get started

```bash
cd tasks/04-pointers-and-values
go test ./...
```

Everything should pass. Then open [Part 1](part-1-copies/).

## The one rule to remember

**Go always passes a copy.** Pass a `Policy` and the function gets a copy of the policy. Pass a
`*Policy` and it gets a copy of the **pointer**, which still points at your original. Almost every
question in this task comes back to that.

## Done?

Work through [`part-5-put-it-together/CHECKLIST.md`](part-5-put-it-together/CHECKLIST.md), then open
a PR from `task/04-pointers-and-values/<your-name>`.

## Further reading

- [A Tour of Go — Pointers](https://go.dev/tour/moretypes/1) and [Methods with pointer receivers](https://go.dev/tour/methods/4)
- [Go FAQ — Should I define methods on values or pointers?](https://go.dev/doc/faq#methods_on_values_or_pointers)
- [Go blog — Slices: usage and internals](https://go.dev/blog/slices-intro)

> The company, people, services and data in this task are fictional.
