package outbound

import (
	"github.com/zakiverse/zakiverse-api/config"
	"github.com/zakiverse/zakiverse-api/src/outbound/firebase"
	"github.com/zakiverse/zakiverse-api/src/outbound/image"
	"github.com/zakiverse/zakiverse-api/src/outbound/tenrai"
	webpush "github.com/zakiverse/zakiverse-api/src/outbound/web_push"
)

type Outbound struct {
	Firebase *firebase.Client
	Image    *image.Client
	Tenrai   *tenrai.Client
	WebPush  *webpush.Client
}

func New(conf config.ConfigConstant) *Outbound {
	return &Outbound{
		Firebase: firebase.New(conf),
		Image:    image.New(),
		Tenrai:   tenrai.New(conf),
		WebPush:  webpush.New(conf),
	}
}

func (o *Outbound) Disconnect() {
	o.Image.Disconnect()
	o.Tenrai.Disconnect()
	o.WebPush.Disconnect()
}
