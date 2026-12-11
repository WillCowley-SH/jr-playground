# Review this: an AI-written test

Someone asked an AI tool to "write tests for Payout" and opened a PR with what it gave them.
**It passes.** Review it as if it were a real PR, **without using AI**.

```go
func TestPayout(t *testing.T) {
	tests := []struct {
		name    string
		claim   Claim
		policy  Policy
		want    int
		wantErr string
	}{
		{"test1", Claim{"filling", 10000}, Policy{[]string{"filling"}, 2500, 100000, 0}, 7500, ""},
		{"test2", Claim{"filling", 0}, Policy{[]string{"filling"}, 2500, 100000, 0}, 0, "claim amount must be more than zero"},
		{"test3", Claim{"crown", 10000}, Policy{[]string{"filling"}, 2500, 100000, 0}, 0, "treatment is not covered by this policy"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Payout(tt.claim, tt.policy)
			if tt.wantErr != "" {
				assert.Equal(t, tt.wantErr, err.Error())
			}
			assert.Equal(t, tt.want, got)
			assert.True(t, got >= 0)
			assert.NotNil(t, tt.policy)
		})
	}
}
```

## What to do

1. Write down **every** problem you can find, and for each one say **why** it matters.
   "It's wrong" isn't enough. Say what could go wrong because of it.
2. Sort them: which would you **block the PR** for, and which are nice-to-haves?
3. One of the problems means a real bug in `Payout` gets through even though the test passes.
   Which one, and how?

Aim for at least **six** problems. Bring your list to review.
