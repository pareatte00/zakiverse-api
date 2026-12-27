package tenrai

import (
	"context"
	"net/url"
	"strconv"
)

type Anime struct {
	MalID        int32
	Title        string
	TitleEnglish string
	Synopsis     string
	Image        string
	Type         string
	Year         int32
	Members      int32
}

type animeData struct {
	MalID        int32  `json:"mal_id"`
	Title        string `json:"title"`
	TitleEnglish string `json:"title_english"`
	Synopsis     string `json:"synopsis"`
	Images       images `json:"images"`
	Type         string `json:"type"`
	Year         int32  `json:"year"`
	Members      int32  `json:"members"`
}

func (d animeData) anime() Anime {
	return Anime{
		MalID:        d.MalID,
		Title:        d.Title,
		TitleEnglish: d.TitleEnglish,
		Synopsis:     d.Synopsis,
		Image:        d.Images.url(),
		Type:         d.Type,
		Year:         d.Year,
		Members:      d.Members,
	}
}

func (o *Client) SearchAnime(ctx context.Context, search string, limit int) ([]Anime, error) {
	var resp struct {
		Data []animeData `json:"data"`
	}
	if _, err := o.get(ctx, "/anime", url.Values{
		"q":     {search},
		"limit": {strconv.Itoa(limit)},
	}, &resp); err != nil {
		return nil, err
	}

	out := make([]Anime, len(resp.Data))
	for i, d := range resp.Data {
		out[i] = d.anime()
	}
	return out, nil
}

func (o *Client) GetAnime(ctx context.Context, malID int32) (anime Anime, found bool, err error) {
	var resp struct {
		Data animeData `json:"data"`
	}
	found, err = o.get(ctx, "/anime/"+strconv.Itoa(int(malID)), nil, &resp)
	if err != nil || !found || resp.Data.MalID == 0 {
		return Anime{}, false, err
	}
	return resp.Data.anime(), true, nil
}
