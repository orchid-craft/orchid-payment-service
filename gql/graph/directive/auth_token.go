package directive

import (
	"github.com/orchid-craft/orchid-payment-service/internal/bootstrap/container"
)

type Directive struct {
	DI *container.DirectInjection
}

func NewDirective(di *container.DirectInjection) *Directive {
	return &Directive{
		DI: di,
	}
}
