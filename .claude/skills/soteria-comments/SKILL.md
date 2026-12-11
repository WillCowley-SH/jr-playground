---
name: soteria-comments
description: Where and how code comments should be written in Soteria Go code. Use when writing or reviewing Go code in Soteria.
---

# Comments in Soteria

Good comments explain why. The code already says what.

## Doc comments

The linter already requires a doc comment on every exported identifier. Write it with `//` line comments, never a `/* */` block. Shape it like this:

- The first sentence starts with the identifier's name and says what it does. It shows in hover tooltips and package listings.
- Then explain why, when that isn't obvious.
- For an exported function with three or more parameters, or a parameter whose meaning isn't obvious, add a `Parameters:` list and a `Returns` line:

```go
// MapFields builds the CoverGo "claim" data for one benefit category of a
// claim submission.
//
// Parameters:
//   - attrs: the claim as the frontend sent it.
//   - relationships: who submitted the claim. Only CreatedBy is used.
//   - category: the benefit category this claim is for.
//
// Returns the fields to send to CoverGo, or an error if attrs is nil or
// category is unspecified.
```

Simple functions and unexported helpers just get the summary sentence.

## Where comments belong

- A comment should explain a decision that the code cannot show: a business rule, a CoverGo, Orpheus or Kafka quirk (such as `// Kafka returns -1 when no offset has been committed for this consumer group.`), a workaround, or why a simpler approach was not taken.
- A comment should use the same domain terms as the code it describes (`consumer group`, not `group`), so a reader doesn't have to work out they mean the same thing.
- A business rule in a comment should name where it comes from (a Jira key, a Confluence page or a person), so it can be checked later.
- An interface's doc comment should link to the implementation of each method, one line per method, because clicking a method on an interface doesn't take the reader to the code that runs. Put them under an `Implemented by:` heading, using Go doc links (square brackets) so the editor turns them into links:

```go
// Implemented by:
//   - CreatePolicy:     [insurancepolicy.Client.CreatePolicy]
//   - SyncPolicy:       [insurancepolicy.Client.SyncPolicy]
```

## What to remove

- A comment that restates the next line (`// set the status` above `claim.Status = ...`) should be removed.
- A struct field should only have a comment when its name and type leave something out, such as units, format or where the value comes from. `MemberName string` needs no comment.
- A `TODO` should carry a Jira key, such as `// TODO(DPI-570): ...`, or be removed.

## What to raise in review

Always raise a new or changed interface whose doc comment doesn't link to the real implementation of every method with Go doc links (see above). This is mandatory, never skip it as borderline, and put it before other findings so the comment limit never squeezes it out.

Also raise a finding when new code adds a `TODO` without a Jira key, adds a comment that only restates the code, or adds a doc comment that doesn't follow the shape above. Keep the comment to one sentence on what to change. Leave existing, unchanged code alone; code that was only moved to another file or renamed counts as unchanged.
