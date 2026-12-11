# Review this: AI-written code

Someone asked an AI tool to "add a function that sends a payment to a dentist through the bank".
The tests pass. Review it as if it were a real PR, **without using AI**.

```go
// PayDentist pays a dentist.
func PayDentist(ctx context.Context, bank BankClient, payment Payment) error {
	account, err := bank.Account(ctx, payment.DentistID)
	if err != nil {
		log.Printf("ERROR: failed to get account: %v", err)
		return errors.New("failed to get account")
	}

	reference, err := bank.Send(ctx, account, payment.AmountPence)
	if err != nil {
		if strings.Contains(err.Error(), "timeout") {
			log.Printf("timeout, retrying")
			reference, _ = bank.Send(ctx, account, payment.AmountPence)
		} else {
			log.Printf("ERROR: send failed: %v", err)
			return fmt.Errorf("Send failed: %v", err)
		}
	}

	if err := savePaymentReference(ctx, payment.ID, reference); err != nil {
		log.Printf("could not save reference")
	}

	return nil
}
```

## What to do

1. List **every** problem, and for each one say **why** it matters, using Parts 1–4.
2. Two of these problems could mean a dentist is paid **twice**, or a payment we can't find later.
   Which, and how?
3. Which would you **block the PR** for, and which are nice-to-haves?
4. Rewrite it the way you'd want to see it, as a code block in this file. (You don't need to solve
   retries properly: say what you'd ask the team.)
