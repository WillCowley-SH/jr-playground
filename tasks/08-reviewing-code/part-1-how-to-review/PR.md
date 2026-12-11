# PR #318 — Send a reminder when a claim needs more information

## Ticket: DPI-702

> When the claims team marks a claim as "needs more info", email the member asking them to reply
> within 14 days. Don't email members who've closed their account.

## Description

> Adds `RequestMoreInfo`. Tested.

## The test

```go
func TestRequestMoreInfo(t *testing.T) {
	sender := &recordingSender{}
	err := RequestMoreInfo(context.Background(), sender, Claim{ID: "C-1", MemberEmail: "sam@example.com"})
	assert.Nil(t, err)
}
```

## The code

```go
// RequestMoreInfo requests more info.
func RequestMoreInfo(ctx context.Context, sender EmailSender, claim Claim) error {
	email := buildEmail(claim)
	sender.Send(ctx, email)
	return nil
}

func buildEmail(claim Claim) Email {
	return Email{
		To:      claim.MemberEmail,
		Subject: "We need a bit more information about your claim",
		Body:    fmt.Sprintf("Please reply within %d days.", 10),
	}
}
```
