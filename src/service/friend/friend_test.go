package friend

import (
	"testing"
	"time"

	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
)

func TestStatusOf(t *testing.T) {
	asker, asked, now := uuid.New(), uuid.New(), time.Now()
	var friendship modelx.Friendship
	friendship.RequesterID, friendship.AddresseeID = asker, asked

	if got := statusOf(friendship, asker); got != StatusSent {
		t.Errorf("the one who asked sees %q", got)
	}
	if got := statusOf(friendship, asked); got != StatusAsked {
		t.Errorf("the one who was asked sees %q", got)
	}

	friendship.AcceptedAt = &now
	if statusOf(friendship, asker) != StatusFriend || statusOf(friendship, asked) != StatusFriend {
		t.Error("both are friends once it is accepted")
	}
}
