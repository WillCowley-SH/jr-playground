# Review this: AI-written code

Someone asked an AI tool to "add a function that suspends members who owe premiums". The tests pass.
Review it as if it were a real PR, **without using AI**.

```go
// GetMembersToSuspend gets the members to suspend.
func GetMembersToSuspend(ms []Member, arr map[string]int, d time.Time) ([]string, int) {
	res := []string{}
	tot := 0
	for _, m := range ms {
		if m.Status != "cancelled" {
			if a, ok := arr[m.ID]; ok {
				if a > 0 {
					if d.Sub(m.LastPaid).Hours()/24 > 60 {
						res = append(res, m.ID)
						tot += a
					} else {
						continue
					}
				}
			}
		}
	}
	return res, tot
}
```

## What to do

1. List **every** problem you can find, and for each one say **why** it matters, using the rules
   from Parts 1–3.
2. Which would you **block the PR** for, and which are nice-to-haves?
3. Rewrite it the way you'd want to see it. (Just in this file, as a code block.)

Aim for at least **six** problems.
