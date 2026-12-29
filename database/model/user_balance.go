package modelx

import "time"

const (
	// MaxFreeEchoTickets is where free tickets stop adding up. Tickets earned as
	// a reward still count on top.
	MaxFreeEchoTickets = 5
	// EchoTicketEvery is how long the next free ticket takes.
	EchoTicketEvery = 4 * time.Hour
)

// EchoTicketsAt is how many Echo tickets the player has now, and since when the
// next free one is on its way. While there are too many for one to come, that is
// now: the wait begins with the ticket that is used. A new player starts with
// them all.
func (b UserBalance) EchoTicketsAt(now time.Time) (tickets int32, since time.Time) {
	if b.EchoTicket >= MaxFreeEchoTickets {
		return b.EchoTicket, now
	}
	if b.EchoTicketAt == nil {
		return MaxFreeEchoTickets, now
	}

	came := max(now.Sub(*b.EchoTicketAt)/EchoTicketEvery, 0)
	if came >= time.Duration(MaxFreeEchoTickets-b.EchoTicket) {
		return MaxFreeEchoTickets, now
	}
	return b.EchoTicket + int32(came), b.EchoTicketAt.Add(came * EchoTicketEvery)
}
