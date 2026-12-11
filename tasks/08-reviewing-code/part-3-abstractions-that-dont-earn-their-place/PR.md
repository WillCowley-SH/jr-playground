# PR #331 — No-claims discount

## Ticket: DPI-715

> Members who haven't claimed for 2 or more full years get 10% off their renewal price. 5 or more
> years: 20%.

## Description

> Adds a flexible, extensible discount engine so we can add more discount types in future.

## The code

```go
type IDiscountStrategy interface {
	Applies(member Member) bool
	Percent(member Member) int
}

type DiscountEngine[T IDiscountStrategy] struct {
	strategies []T
	options    engineOptions
}

type engineOptions struct {
	roundUp      bool
	maxPercent   int
	auditLogging bool
}

type EngineOption func(*engineOptions)

func WithRoundUp() EngineOption        { return func(o *engineOptions) { o.roundUp = true } }
func WithMaxPercent(p int) EngineOption { return func(o *engineOptions) { o.maxPercent = p } }
func WithAuditLogging() EngineOption   { return func(o *engineOptions) { o.auditLogging = true } }

type DiscountEngineFactory struct{}

func (f DiscountEngineFactory) Create(opts ...EngineOption) *DiscountEngine[IDiscountStrategy] {
	engine := &DiscountEngine[IDiscountStrategy]{options: engineOptions{maxPercent: 100}}
	for _, opt := range opts {
		opt(&engine.options)
	}
	engine.strategies = []IDiscountStrategy{noClaimsStrategy{}}
	return engine
}

func (e *DiscountEngine[T]) Calculate(member Member, pricePence int) int {
	percent := 0
	for _, s := range e.strategies {
		if s.Applies(member) {
			percent += s.Percent(member)
		}
	}
	percent = min(percent, e.options.maxPercent)
	return pricePence - pricePence*percent/100
}

type noClaimsStrategy struct{}

func (noClaimsStrategy) Applies(member Member) bool { return member.YearsWithoutClaim >= 2 }
func (noClaimsStrategy) Percent(member Member) int {
	if member.YearsWithoutClaim >= 5 {
		return 20
	}
	return 10
}
```

It's called like this, in the one place it's used:

```go
price := DiscountEngineFactory{}.Create().Calculate(member, renewalPence)
```
