# Review this: an AI-written "refactor"

Someone asked an AI tool to "make the renewals job more readable and follow clean code". It turned
one 30-line function into this. The tests pass. Review it as if it were a real PR, **without using AI**.

```go
type RenewalsProcessor interface {
	Process(ctx context.Context) error
}

type RenewalsProcessorFactory struct{}

func (f *RenewalsProcessorFactory) Create(cfg *Config, deps *Dependencies) RenewalsProcessor {
	return &renewalsProcessorImpl{cfg: cfg, deps: deps}
}

type renewalsProcessorImpl struct {
	cfg  *Config
	deps *Dependencies
}

func (p *renewalsProcessorImpl) Process(ctx context.Context) error {
	return p.executeProcessing(ctx)
}

func (p *renewalsProcessorImpl) executeProcessing(ctx context.Context) error {
	members, err := p.fetchMembers(ctx)
	if err != nil {
		return err
	}
	return p.handleMembers(ctx, members)
}

func (p *renewalsProcessorImpl) fetchMembers(ctx context.Context) ([]Member, error) {
	return p.deps.Store.MembersDueRenewal(ctx, p.cfg.Today)
}

func (p *renewalsProcessorImpl) handleMembers(ctx context.Context, members []Member) error {
	for _, m := range members {
		if err := p.handleMember(ctx, m); err != nil {
			return err
		}
	}
	return nil
}

func (p *renewalsProcessorImpl) handleMember(ctx context.Context, m Member) error {
	return p.processMemberRenewal(ctx, m)
}

func (p *renewalsProcessorImpl) processMemberRenewal(ctx context.Context, m Member) error {
	return p.deps.Store.Renew(ctx, m.ID, p.cfg.Today)
}
```

## What to do

1. Count the hops from `Process` to `Store.Renew`. How many do real work?
2. List **every** problem, using Parts 1–4 (and tasks 02 and 03), and say **why** each matters.
3. There's an interface and a factory here. What are they for? Would you keep them? (Hint: how many
   implementations are there, and does a test need to fake this?)
4. Rewrite it the way you'd want to see it, as a code block in this file.
