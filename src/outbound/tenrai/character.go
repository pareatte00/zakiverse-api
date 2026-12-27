package tenrai

import (
	"context"
	"net/url"
	"strconv"
)

type Character struct {
	MalID     int32
	Name      string
	Image     string
	Favorites int32
	// IsMain is only known for the characters of one anime.
	IsMain bool
}

type characterData struct {
	MalID     int32  `json:"mal_id"`
	Name      string `json:"name"`
	Images    images `json:"images"`
	Favorites int32  `json:"favorites"`
}

// SearchCharacters lists the most favorited matches first.
func (o *Client) SearchCharacters(ctx context.Context, search string, limit int) ([]Character, error) {
	var resp struct {
		Data []characterData `json:"data"`
	}
	if _, err := o.get(ctx, "/characters", url.Values{
		"q":        {search},
		"limit":    {strconv.Itoa(limit)},
		"order_by": {"favorites"},
		"sort":     {"desc"},
	}, &resp); err != nil {
		return nil, err
	}

	out := make([]Character, len(resp.Data))
	for i, d := range resp.Data {
		out[i] = Character{MalID: d.MalID, Name: displayName(d.Name), Image: d.Images.url(), Favorites: d.Favorites}
	}
	return out, nil
}

func (o *Client) GetAnimeCharacters(ctx context.Context, animeMalID int32) ([]Character, error) {
	var resp struct {
		Data []struct {
			Character characterData `json:"character"`
			Role      string        `json:"role"`
			Favorites int32         `json:"favorites"`
		} `json:"data"`
	}
	if _, err := o.get(ctx, "/anime/"+strconv.Itoa(int(animeMalID))+"/characters", nil, &resp); err != nil {
		return nil, err
	}

	out := make([]Character, len(resp.Data))
	for i, d := range resp.Data {
		out[i] = Character{
			MalID:     d.Character.MalID,
			Name:      displayName(d.Character.Name),
			Image:     d.Character.Images.url(),
			Favorites: d.Favorites,
			IsMain:    d.Role == "Main",
		}
	}
	return out, nil
}

// Role is one anime a character appears in.
type Role struct {
	Anime  Anime
	IsMain bool
}

type CharacterDetail struct {
	Character

	Pictures []string
	Roles    []Role
}

func (o *Client) GetCharacter(ctx context.Context, malID int32) (character CharacterDetail, found bool, err error) {
	path := "/characters/" + strconv.Itoa(int(malID))
	var resp struct {
		Data struct {
			characterData

			Anime []struct {
				Role  string    `json:"role"`
				Anime animeData `json:"anime"`
			} `json:"anime"`
		} `json:"data"`
	}
	found, err = o.get(ctx, path+"/full", nil, &resp)
	if err != nil || !found || resp.Data.MalID == 0 {
		return CharacterDetail{}, false, err
	}
	var pictures struct {
		Data []struct {
			images
		} `json:"data"`
	}
	if _, err := o.get(ctx, path+"/pictures", nil, &pictures); err != nil {
		return CharacterDetail{}, false, err
	}

	data := resp.Data
	character.Character = Character{MalID: data.MalID, Name: displayName(data.Name), Image: data.Images.url(), Favorites: data.Favorites}
	for _, picture := range pictures.Data {
		if link := picture.url(); link != "" {
			character.Pictures = append(character.Pictures, link)
		}
	}
	for _, role := range data.Anime {
		character.Roles = append(character.Roles, Role{Anime: role.Anime.anime(), IsMain: role.Role == "Main"})
	}
	return character, true, nil
}
