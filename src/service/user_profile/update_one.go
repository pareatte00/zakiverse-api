package userprofile

import (
	"context"
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/src/repository"
	pgerror "github.com/zakiverse/zakiverse-api/src/repository/pg_error"
	"github.com/zakiverse/zakiverse-api/src/service/challenge"
	opt "github.com/zakiverse/zakiverse-api/util/optional"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

const (
	minNameLength = 3
	maxNameLength = 20
	maxBioLength  = 60
)

// Letters and numbers of any language, with single spaces, dots, lines and
// dashes between them.
var nameFormat = regexp.MustCompile(`^[\p{L}\p{M}\p{N}]+([ ._-][\p{L}\p{M}\p{N}]+)*$`)

type UpdateOneParam struct {
	Name     opt.Optional[string]
	Bio      opt.Optional[string]
	Showcase opt.Optional[[]uuid.UUID]
	Picture  opt.Optional[*string]
	Cover    opt.Optional[*string]
	Frame    opt.Optional[*string]
	Title    opt.Optional[*string]
}

// UpdateOne changes only what is given. A player can wear what they have.
func (s *Service) UpdateOne(ctx context.Context, userID uuid.UUID, param UpdateOneParam) (Detail, code.I) {
	patch, codeErr := s.patch(ctx, userID, param)
	if !codeErr.OK() {
		return Detail{}, codeErr
	}
	name, codeErr := s.checkName(ctx, userID, param.Name)
	if !codeErr.OK() {
		return Detail{}, codeErr
	}

	codeErr = s.repository.TxFuncCode(ctx, func(txRepo *repository.Repository) code.I {
		if err := txRepo.UserProfile.Ensure(ctx, userID); err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		if err := txRepo.UserProfile.UpdateOne(ctx, userID, patch); err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		if name == "" {
			return code.OK()
		}
		_, _, err := txRepo.Account.UpdateOne(ctx, userID, modelx.AccountPatch{Username: opt.Defined(name), IsNameChosen: opt.Defined(true)})
		if pgerror.IsUniqueViolation(err) {
			return code.ProfileNameTaken.Err()
		}
		if err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		return code.OK()
	})
	if !codeErr.OK() {
		return Detail{}, codeErr
	}
	return s.FindOne(ctx, userID.String())
}

// checkName returns the name to save, empty for none.
func (s *Service) checkName(ctx context.Context, userID uuid.UUID, given opt.Optional[string]) (string, code.I) {
	if opt.IsUndefined(given) {
		return "", code.OK()
	}
	name := strings.TrimSpace(given.V)
	if !isName(name) {
		return "", code.ProfileNameInvalid.Err()
	}
	other, found, err := s.repository.Account.FindOneByUsername(ctx, name)
	if err != nil {
		return "", code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if found && other.ID != userID {
		return "", code.ProfileNameTaken.Err()
	}
	return name, code.OK()
}

func isName(name string) bool {
	length := utf8.RuneCountInString(name)
	return length >= minNameLength && length <= maxNameLength && nameFormat.MatchString(name)
}

func (s *Service) patch(ctx context.Context, userID uuid.UUID, param UpdateOneParam) (patch modelx.UserProfilePatch, codeErr code.I) {
	patch.Picture, patch.Cover, patch.Frame, patch.Title = param.Picture, param.Cover, param.Frame, param.Title
	if opt.IsDefined(param.Bio) {
		bio := strings.TrimSpace(param.Bio.V)
		if utf8.RuneCountInString(bio) > maxBioLength {
			return patch, code.ProfileBioTooLong.Err()
		}
		patch.Bio = opt.Defined(bio)
	}

	isWearing := opt.IsDefinedAndNotNil(param.Picture) || opt.IsDefinedAndNotNil(param.Cover) || opt.IsDefinedAndNotNil(param.Frame) || opt.IsDefinedAndNotNil(param.Title)
	if opt.IsUndefined(param.Showcase) && !isWearing {
		return patch, code.OK()
	}

	closet, err := s.findCloset(ctx, userID, isWearing)
	if err != nil {
		return patch, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if opt.IsDefined(param.Showcase) {
		if len(param.Showcase.V) > maxShowcaseCards {
			return patch, code.ShowcaseTooMany.Err()
		}
		for _, id := range param.Showcase.V {
			if id != uuid.Nil && !closet.cards[id] {
				return patch, code.ShowcaseCardNotOwned.Err()
			}
		}
		showcase, err := json.Marshal(append([]uuid.UUID{}, param.Showcase.V...))
		if err != nil {
			return patch, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		patch.ShowcaseCards = opt.Defined(string(showcase))
	}

	isAllowed := func(given opt.Optional[*string], has func(string) bool) bool {
		return !opt.IsDefinedAndNotNil(given) || has(*given.V)
	}
	if !isAllowed(param.Picture, closet.hasPicture) || !isAllowed(param.Cover, closet.hasCover) || !isAllowed(param.Frame, closet.hasFrame) || !isAllowed(param.Title, closet.hasTitle) {
		return patch, code.ProfileLookNotOwned.Err()
	}
	return patch, code.OK()
}

// closet is what a player can wear.
type closet struct {
	cards map[uuid.UUID]bool
	packs map[uuid.UUID]bool
	// earned maps a challenge that is done to its definition.
	earned map[string]challenge.Definition
}

func (s *Service) findCloset(ctx context.Context, userID uuid.UUID, withChallenges bool) (closet, error) {
	out := closet{cards: map[uuid.UUID]bool{}, packs: map[uuid.UUID]bool{}, earned: map[string]challenge.Definition{}}
	cards, err := s.repository.UserCard.FindAllCards(ctx, userID)
	if err != nil {
		return out, trace.Wrap(err)
	}
	for _, card := range cards {
		out.cards[card.Card.ID] = true
	}
	if !withChallenges {
		return out, nil
	}

	collection, err := s.collection(ctx, userID)
	if err != nil {
		return out, trace.Wrap(err)
	}
	for _, pack := range collection.Packs {
		out.packs[pack.ID] = slices.ContainsFunc(pack.CardIDs, func(id uuid.UUID) bool { return out.cards[id] })
	}
	overview, err := s.challenge.Overview(ctx, userID)
	if err != nil {
		return out, trace.Wrap(err)
	}
	for _, status := range overview.Statuses {
		if status.IsEarned {
			out.earned[status.Code] = status.Definition
		}
	}
	return out, nil
}

func (c closet) hasOwn(code, kind string) bool {
	given, from, ok := challenge.OwnArt(code)
	definition, isEarned := c.earned[from]
	return ok && isEarned && given == kind && definition.Gives == kind
}

func (c closet) hasPicture(code string) bool {
	id, isCard := idOf(code, cardPrefix)
	return isCard && c.cards[id] || c.hasOwn(code, "picture")
}

func (c closet) hasCover(code string) bool {
	card, isCard := idOf(code, cardPrefix)
	pack, isPack := idOf(code, packPrefix)
	return isCard && c.cards[card] || isPack && c.packs[pack] || c.hasOwn(code, "cover")
}

func (c closet) hasFrame(code string) bool {
	definition, isEarned := c.earned[code]
	return isEarned && definition.Group == challenge.GroupFrames || c.hasOwn(code, "frame")
}

func (c closet) hasTitle(code string) bool {
	definition, isEarned := c.earned[code]
	return isEarned && definition.Group != challenge.GroupFrames
}
