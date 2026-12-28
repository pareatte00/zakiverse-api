package userprofile

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/pagination"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	packrepo "github.com/zakiverse/zakiverse-api/src/repository/pack"
	"github.com/zakiverse/zakiverse-api/src/service/challenge"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

const (
	defaultFrame = "common"
	cardPrefix   = "card:"
	packPrefix   = "pack:"
)

// Art is a picture or cover. Image is empty for the ones the website draws itself.
type Art struct {
	Code  string
	Image string
}

// Look is how other players see somebody.
type Look struct {
	Account modelx.Account
	Profile modelx.UserProfile
	// Picture is nil for who shows the picture they sign in with.
	Picture *Art
	Cover   *Art
	Frame   string
	Title   *challenge.Definition
}

// FindLooks puts together the look of each account, in the same order.
func (s *Service) FindLooks(ctx context.Context, accounts []modelx.Account) ([]Look, error) {
	ids := make([]uuid.UUID, len(accounts))
	for i, account := range accounts {
		ids[i] = account.ID
	}
	profiles, err := s.repository.UserProfile.FindAllByUserIds(ctx, ids)
	if err != nil {
		return nil, trace.Wrap(err)
	}

	var arts, titles []string
	for _, profile := range profiles {
		for _, art := range []*string{profile.Picture, profile.Cover} {
			if art != nil {
				arts = append(arts, *art)
			}
		}
		if profile.Title != nil {
			titles = append(titles, *profile.Title)
		}
	}
	images, err := s.findImages(ctx, arts)
	if err != nil {
		return nil, trace.Wrap(err)
	}
	definitions, err := s.challenge.Definitions(ctx, titles)
	if err != nil {
		return nil, trace.Wrap(err)
	}

	looks := make([]Look, len(accounts))
	for i, account := range accounts {
		profile := profiles[account.ID]
		look := Look{Account: account, Profile: profile, Frame: defaultFrame}
		look.Picture, look.Cover = artOf(profile.Picture, images), artOf(profile.Cover, images)
		if profile.Frame != nil {
			look.Frame = *profile.Frame
		}
		if profile.Title != nil {
			if definition, ok := definitions[*profile.Title]; ok {
				look.Title = &definition
			}
		}
		looks[i] = look
	}
	return looks, nil
}

// artOf is nil for a card or pack that is no longer there.
func artOf(code *string, images map[string]string) *Art {
	if code == nil {
		return nil
	}
	image, found := images[*code]
	if !found && !isOwnArt(*code) {
		return nil
	}
	return &Art{Code: *code, Image: image}
}

func isOwnArt(code string) bool {
	_, _, ok := challenge.OwnArt(code)
	return ok
}

// findImages maps the codes of cards and packs to their image.
func (s *Service) findImages(ctx context.Context, codes []string) (map[string]string, error) {
	images := map[string]string{}
	var cardIDs, packIDs []uuid.UUID
	for _, code := range codes {
		if id, ok := idOf(code, cardPrefix); ok {
			cardIDs = append(cardIDs, id)
		}
		if id, ok := idOf(code, packPrefix); ok {
			packIDs = append(packIDs, id)
		}
	}

	cards, err := s.repository.Card.FindAllByIds(ctx, cardIDs)
	if err != nil {
		return nil, trace.Wrap(err)
	}
	for _, card := range cards {
		images[cardPrefix+card.ID.String()] = card.Image
	}
	if len(packIDs) == 0 {
		return images, nil
	}
	packs, err := s.repository.Pack.FindAll(ctx, packrepo.FindAllParam{Pagination: pagination.New().SetPageSize(int64(len(packIDs))), IDs: packIDs})
	if err != nil {
		return nil, trace.Wrap(err)
	}
	for _, pack := range packs.Data {
		images[packPrefix+pack.ID.String()] = pack.Image
	}
	return images, nil
}

func idOf(code, prefix string) (uuid.UUID, bool) {
	text, ok := strings.CutPrefix(code, prefix)
	if !ok {
		return uuid.Nil, false
	}
	id, err := uuid.Parse(text)
	return id, err == nil
}
