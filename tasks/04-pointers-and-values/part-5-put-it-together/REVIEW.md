# Review this: AI-written code

Someone asked an AI tool to "add a way to transfer a member to a different plan". The tests pass.
Review it as if it were a real PR, **without using AI**.

```go
// Transfer moves a member to a new plan.
func Transfer(member *Member, newPlan *string, effectiveFrom *time.Time) *Member {
	if *newPlan == member.Plan {
		return member
	}

	updated := member
	updated.Plan = *newPlan
	updated.PlanChangedAt = effectiveFrom
	updated.History = member.History
	updated.History = append(updated.History, member.Plan)

	return updated
}

// FindByPlan returns members on a plan.
func FindByPlan(members map[string]*Member, plan string) []*Member {
	var found []*Member
	for _, member := range members {
		if member.Plan == plan {
			found = append(found, member)
		}
	}
	return found
}
```

## What to do

1. List **every** problem, and for each one say **why** it matters, using Parts 1–4.
2. There's a real bug in `Transfer`: the caller's original member is changed even though the
   function returns an "updated" one. Explain exactly why, line by line.
3. Which would you **block the PR** for, and which are nice-to-haves?
4. Rewrite it the way you'd want to see it, as a code block in this file.
