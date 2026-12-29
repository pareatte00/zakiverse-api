package modelx

import "time"

// MaxFreeEchoTickets is where the free daily ticket stops adding up. Tickets
// earned as a reward still count on top.
const MaxFreeEchoTickets = 5

// EchoTicketsOn is how many Echo tickets the player has on a game day: those
// left, and a free one for every day since. A new player starts with them all.
func (b UserBalance) EchoTicketsOn(day time.Time) int32 {
	if b.EchoTicket >= MaxFreeEchoTickets {
		return b.EchoTicket
	}
	if b.EchoTicketDay == nil {
		return MaxFreeEchoTickets
	}

	days := max(int32(day.Sub(*b.EchoTicketDay)/(24*time.Hour)), 0)
	return min(b.EchoTicket+min(days, MaxFreeEchoTickets), MaxFreeEchoTickets)
}
