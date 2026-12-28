package task

import (
	modelInit "github.com/orchid-craft/orchid-payment-service/cmd/task/init/model"
	"github.com/orchid-craft/orchid-payment-service/internal/bootstrap/container"

	"github.com/yudhiana/logos"
)

type initTask struct {
	di   *container.DirectInjection
	init modelInit.Init
	log  *logos.LogEntry
}

func NewTask(di *container.DirectInjection, init modelInit.Init) *initTask {
	return &initTask{
		di:   di,
		init: init,
		log:  logos.NewLogger(),
	}
}

func (base *initTask) Start() (err error) {
	base.log.Info("Initialize task init")
	return nil
}
