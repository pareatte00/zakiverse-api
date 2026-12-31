package pack

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	"github.com/zakiverse/zakiverse-api/src/repository"
	usercardrepo "github.com/zakiverse/zakiverse-api/src/repository/user_card"
	userpullhistoryrepo "github.com/zakiverse/zakiverse-api/src/repository/user_pull_history"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type LevelUp struct {
	OldLevel int32
	NewLevel int32
}

type PulledCard struct {
	Card        CardDetail
	IsPity      bool
	IsFeatured  bool
	IsNew       bool
	LevelUp     *LevelUp
	CoinsGained int32
}

type PullPayload struct {
	Cards      []PulledCard
	Coin       int32
	CoinSpent  int32
	CoinGained int32
}

// Pull spends coins on opening the pack the given number of times in a row and
// grants the cards. Payment, pity, cards and history commit together: a pull that fails
// anywhere costs nothing.
func (s *Service) Pull(ctx context.Context, userID, packID uuid.UUID, packs int32) (PullPayload, code.I) {
	pack, codeErr := s.findPullable(ctx, packID)
	if !codeErr.OK() {
		return PullPayload{}, codeErr
	}

	cards, err := s.repository.PackCard.FindAllByPack(ctx, packID)
	if err != nil {
		return PullPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}

	settings := pack.PackConfig()
	byRarity := groupByRarity(cards)
	rates := availableRates(settings.RarityRates, byRarity)
	if len(rates) == 0 {
		return PullPayload{}, code.PackNotActive.Err()
	}

	count := packs * pack.CardsPerPull
	cost := packs * s.config.Game.CostOf(hasEventCard(cards))

	payload := PullPayload{CoinSpent: cost}
	codeErr = s.repository.TxFuncCode(ctx, func(txRepo *repository.Repository) code.I {
		if err := txRepo.UserBalance.Ensure(ctx, userID); err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		// Paying first locks the balance, so one user's pulls run one at a time
		// and the pity counters read below cannot go stale.
		balance, ok, err := txRepo.UserBalance.DeductCoin(ctx, userID, cost)
		if err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		if !ok {
			return code.InsufficientCoins.Err()
		}

		counters, err := txRepo.UserPackPity.FindCounters(ctx, userID, packID)
		if err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}

		last, err := findLastCards(ctx, txRepo, userID, packID, byRarity)
		if err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}

		history := make([]userpullhistoryrepo.CreateManyParam, 0, count)
		for range count {
			rarity, isPity := rollRarity(rates, settings.Pity, counters)
			card, isFeatured := rollCard(withoutLast(byRarity[rarity], last[rarity]))
			if _, isHeldBack := last[rarity]; isHeldBack {
				last[rarity] = append(last[rarity], card.CardID)
			}
			advancePity(counters, rates, rarity)

			pulled := PulledCard{Card: card, IsPity: isPity, IsFeatured: isFeatured}
			if codeErr := s.grant(ctx, txRepo, userID, &pulled); !codeErr.OK() {
				return codeErr
			}

			payload.Cards = append(payload.Cards, pulled)
			payload.CoinGained += pulled.CoinsGained
			history = append(history, userpullhistoryrepo.CreateManyParam{
				UserID:     userID,
				PackID:     packID,
				CardID:     card.CardID,
				Rarity:     card.Card.Rarity,
				IsPity:     isPity,
				IsFeatured: isFeatured,
				IsNew:      pulled.IsNew,
			})
		}

		if err := txRepo.UserPackPity.UpsertCounters(ctx, userID, packID, counters); err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		if err := txRepo.UserPullHistory.CreateMany(ctx, history); err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}

		if err := s.createEchoes(ctx, txRepo, userID, packID, payload.Cards, pack.CardsPerPull); err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}

		if payload.CoinGained > 0 {
			balance, _, err = txRepo.UserBalance.AddCoin(ctx, userID, payload.CoinGained)
			if err != nil {
				return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
			}
		}
		payload.Coin = balance.Coin
		return code.OK()
	})
	if !codeErr.OK() {
		return PullPayload{}, codeErr
	}
	s.notifyBigPull(ctx, userID, payload.Cards)
	return payload, code.OK()
}

// findPullable returns the pack if it can be pulled now: its pool is active and,
// when the pool rotates, the pack is in the current rotation.
func (s *Service) findPullable(ctx context.Context, packID uuid.UUID) (modelx.Pack, code.I) {
	pack, found, err := s.repository.Pack.FindOneById(ctx, packID)
	if err != nil {
		return modelx.Pack{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if !found {
		return modelx.Pack{}, code.ModelNotFound.Err()
	}
	if pack.PoolID == nil {
		return modelx.Pack{}, code.BannerNotActive.Err()
	}

	pool, found, err := s.repository.PackPool.FindOneById(ctx, *pack.PoolID)
	if err != nil {
		return modelx.Pack{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if !found || !pool.IsActive {
		return modelx.Pack{}, code.BannerNotActive.Err()
	}
	if pool.RotationType == model.RotationType_None {
		return pack, code.OK()
	}

	current, err := s.repository.Pack.FindAllCurrentByPool(ctx, pool.ID, pool.ActiveCount)
	if err != nil {
		return modelx.Pack{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	for _, candidate := range current {
		if candidate.ID == packID {
			return pack, code.OK()
		}
	}
	return modelx.Pack{}, code.PackNotInRotation.Err()
}

// grant gives the user a pulled card: a new one is added, and a duplicate levels up
// and pays coins by its rarity. Each after the top level pays less.
// The coins are only recorded on pulled; Pull credits them once.
func (s *Service) grant(ctx context.Context, txRepo *repository.Repository, userID uuid.UUID, pulled *PulledCard) code.I {
	cardID := pulled.Card.CardID
	owned, found, err := txRepo.UserCard.FindOneByUserAndCard(ctx, userID, cardID)
	if err != nil {
		return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}

	if !found {
		if _, err := txRepo.UserCard.CreateOne(ctx, usercardrepo.CreateOneParam{UserID: userID, CardID: cardID}); err != nil {
			return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		pulled.IsNew = true
		return code.OK()
	}

	updated, leveled, err := txRepo.UserCard.IncrementLevel(ctx, userID, cardID)
	if err != nil {
		return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if leveled {
		pulled.LevelUp = &LevelUp{OldLevel: owned.Level, NewLevel: updated.Level}
		pulled.CoinsGained = int32(s.config.Game.LevelUpCoins[pulled.Card.Card.Rarity.String()])
		return code.OK()
	}

	pulled.CoinsGained = int32(s.config.Game.OverflowCoins[pulled.Card.Card.Rarity.String()])
	return code.OK()
}
