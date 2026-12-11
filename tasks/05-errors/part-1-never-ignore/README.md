# Part 1 — Never ignore an error

In Go, a function that can fail returns an `error` as its last value. Nothing makes you look at
it. That's the danger.

## The code

`example.go` reads the job's batch size from a setting:

```go
BatchSize("50")    // 50, nil
BatchSize("fifty") // 0, error: batch size "fifty" is not a number: ...
```

## ✅ Good

```go
size, err := strconv.Atoi(raw)
if err != nil {
	return 0, fmt.Errorf("batch size %q is not a number: %w", raw, err)
}
```

## ❌ Bad

```go
size, _ := strconv.Atoi(raw)
```

```go
json.Unmarshal(body, &claim)
```

## Why

**An ignored error turns into a wrong answer.** If `raw` is `"fifty"`, `strconv.Atoi` returns `0`
and an error. Throw the error away with `_` and you carry on with `0` as if it were real. The job
runs with a batch size of 0, or a date of 1 January year 1, or an empty claim, and the problem
shows up somewhere else, much later, with no clue where it came from.

**A crash now beats a wrong answer later.** Failing straight away, with a message that says what
was wrong, takes a minute to fix. A wrong value that's been saved, sent to a dentist or paid out
can take weeks to untangle.

**`json.Unmarshal(body, &claim)` with no `err :=`** is the same thing, just harder to spot. The
linter (`errcheck`) catches it, so the build fails, but it's better not to write it.

**If you really mean to ignore an error, say why.** It's very rare. When it happens, write
`_ = file.Close() // already read everything we need; a close error can't lose data` so the next
reader knows it was a decision, not a slip.

<br>

---

# ✏️ ✏️ ✏️ YOUR TURN: TASK 1 ✏️ ✏️ ✏️

## 👉 This is your task, in `exercise_test.go` and then `exercise.go`.

> `ParseSchedule` ignores both of its errors.
>
> 1. Write a test that passes a bad date, and one that passes a bad number. What does
>    `ParseSchedule` give back today? Write that down in your PR: would anyone notice?
> 2. Change it to return `(Schedule, error)`, and return an error for each bad setting. Say **which**
>    setting was wrong and what it was, like `BatchSize` does.
> 3. Should `EVERY_MINUTES` of `0` be allowed? Decide, and test it.
>
> ```bash
> go test ./part-1-never-ignore/ -v
> ```

---

<br>

**Next:** [Part 2 — Add context](../part-2-add-context/)
