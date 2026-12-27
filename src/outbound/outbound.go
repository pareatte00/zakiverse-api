package outbound

import (
	"github.com/zakiverse/zakiverse-api/config"
	"github.com/zakiverse/zakiverse-api/src/outbound/discord"
	"github.com/zakiverse/zakiverse-api/src/outbound/firebase"
	"github.com/zakiverse/zakiverse-api/src/outbound/image"
	"github.com/zakiverse/zakiverse-api/src/outbound/tenrai"
)

type Outbound struct {
	Discord  *discord.Client
	Firebase *firebase.Client
	Image    *image.Client
	Tenrai   *tenrai.Client
}

func New(conf config.ConfigConstant) *Outbound {
	return &Outbound{
		Discord:  discord.New(conf),
		Firebase: firebase.New(conf),
		Image:    image.New(),
		Tenrai:   tenrai.New(conf),
	}
}

func (o *Outbound) Disconnect() {
	o.Discord.Disconnect()
	o.Image.Disconnect()
	o.Tenrai.Disconnect()
}
