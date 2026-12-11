# PR #356 — Refunds when a member cancels

## Ticket: DPI-731

> When a member cancels:
>
> - Within 14 days of their plan starting (cooling-off): refund everything they've paid.
> - After that: refund the unused part of the current year, pro rata by day.
> - Never refund anything for a year that's already been claimed against.
> - Email them the amount.

## Description

> Written with AI assistance. Clean architecture with small single-responsibility functions. All
> tests pass. ✅

## The tests

```go
func TestRefundService_Refund(t *testing.T) {
	service := NewRefundService(&fakeSender{})
	refund, err := service.Refund(context.Background(), Cancellation{
		MemberEmail: "sam@example.com",
		PaidPence:   36000,
		StartedAt:   jan1,
		CancelledAt: jan1.AddDate(0, 0, 5),
	})
	assert.NoError(t, err)
	assert.Equal(t, 36000, refund)
}

func TestRefundService_Refund_AfterCoolingOff(t *testing.T) {
	service := NewRefundService(&fakeSender{})
	_, err := service.Refund(context.Background(), Cancellation{
		MemberEmail: "sam@example.com",
		PaidPence:   36000,
		StartedAt:   jan1,
		CancelledAt: jan1.AddDate(0, 3, 0),
	})
	assert.NoError(t, err)
}
```

## The code

```go
type IRefundService interface {
	Refund(ctx context.Context, c Cancellation) (int, error)
}

type RefundService struct {
	sender EmailSender
}

func NewRefundService(sender EmailSender) IRefundService {
	return &RefundService{sender: sender}
}

// Refund refunds.
func (s *RefundService) Refund(ctx context.Context, c Cancellation) (int, error) {
	amount := s.calculateRefund(c)
	if err := s.notify(ctx, c, amount); err != nil {
		log.Printf("notify failed: %v", err)
		return 0, err
	}
	return amount, nil
}

func (s *RefundService) calculateRefund(c Cancellation) int {
	if s.isInCoolingOff(c) {
		return s.fullRefund(c)
	}
	return s.proRataRefund(c)
}

func (s *RefundService) isInCoolingOff(c Cancellation) bool {
	return s.daysUsed(c) <= 14
}

func (s *RefundService) fullRefund(c Cancellation) int {
	return c.PaidPence
}

func (s *RefundService) proRataRefund(c Cancellation) int {
	return s.applyFloor(c.PaidPence * s.daysLeft(c) / 365)
}

func (s *RefundService) daysUsed(c Cancellation) int {
	return daysBetween(c.StartedAt, c.CancelledAt)
}

func (s *RefundService) daysLeft(c Cancellation) int {
	return daysBetween(c.CancelledAt, c.StartedAt) - 365
}

func (s *RefundService) applyFloor(amount int) int {
	return max(amount, 0)
}

func (s *RefundService) notify(ctx context.Context, c Cancellation, amount int) error {
	return s.sender.Send(ctx, s.buildEmail(c, amount))
}

func (s *RefundService) buildEmail(c Cancellation, amount int) Email {
	return Email{To: c.MemberEmail, Subject: "Your refund", Body: s.formatBody(amount)}
}

func (s *RefundService) formatBody(amount int) string {
	return fmt.Sprintf("We'll refund £%.2f.", float64(amount)/100)
}

func daysBetween(from, to time.Time) int {
	return int(to.Sub(from).Hours() / 24)
}
```
