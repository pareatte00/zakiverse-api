package outbound

import (
	"github.com/zakiverse/zakiverse-api/config"
	"github.com/zakiverse/zakiverse-api/src/outbound/discord"
	"github.com/zakiverse/zakiverse-api/src/outbound/image"
)

type Outbound struct {
	Discord *discord.Client
	Image   *image.Client
}

func New(conf config.ConfigConstant) *Outbound {
	return &Outbound{
		Discord: discord.New(conf),
		Image:   image.New(),
	}
}

func (o *Outbound) Disconnect() {
	o.Discord.Disconnect()
	o.Image.Disconnect()
}
