# Review this: AI-written "dependency injection"

Someone asked an AI tool to "add dependency injection to the receipts code so it follows best
practice". The tests pass. Review it as if it were a real PR, **without using AI**.

```go
type IClock interface{ Now() time.Time }
type IFormatter interface{ FormatPounds(pence int) string }
type IReceiptBuilder interface{ Build(payment Payment) Email }
type IEmailSender interface{ Send(ctx context.Context, email Email) error }
type ILogger interface{ Error(msg string, args ...any) }

type Container struct {
	services map[string]any
}

func (c *Container) Register(name string, service any) { c.services[name] = service }
func (c *Container) Resolve(name string) any          { return c.services[name] }

var AppContainer = &Container{services: map[string]any{}}

type ReceiptService struct{}

func (s *ReceiptService) SendReceipt(ctx context.Context, payment Payment) error {
	sender := AppContainer.Resolve("emailSender").(IEmailSender)
	builder := AppContainer.Resolve("receiptBuilder").(IReceiptBuilder)
	logger := AppContainer.Resolve("logger").(ILogger)

	email := builder.Build(payment)
	if err := sender.Send(ctx, email); err != nil {
		logger.Error("send failed", "error", err)
		return err
	}
	return nil
}
```

## What to do

1. Is this dependency injection? Looking at `ReceiptService`'s type and `SendReceipt`'s signature,
   can you tell what it needs? Compare it with Part 4.
2. Which of the five interfaces earn their place (Part 2's rule)? Which don't, and why?
3. What happens at run time if someone forgets to `Register("logger", ...)`, or registers it with a
   typo? When would you find out?
4. List **every** other problem, and say **why** each matters.
5. Rewrite it the way you'd want to see it, as a code block in this file.
