package main

import (
	"path"
)

type AnimeType string

const (
	TypeTV      AnimeType = "TV"
	TypeOVA     AnimeType = "OVA"
	TypeMovie   AnimeType = "Movie"
	TypeSpecial AnimeType = "Special"
	TypeONA     AnimeType = "ONA"
	TypeMusic   AnimeType = "Music"
)

type AnimeStatus string

const (
	StatusFinished  AnimeStatus = "Finished Airing"
	StatusCurrently AnimeStatus = "Currently Airing"
	StatusNotYet    AnimeStatus = "Not yet aired"
)

type AnimeRating string

const (
	RatingG     AnimeRating = "G - All Ages"
	RatingPG    AnimeRating = "PG - Children"
	RatingPG13  AnimeRating = "PG-13 - Teens 13 or older"
	RatingR     AnimeRating = "R - 17+ (violence & profanity)"
	RatingRPlus AnimeRating = "R+ - Mild Nudity"
	RatingRx    AnimeRating = "Rx - Hentai"
)

type AnimeSeason string

const (
	SeasonSpring AnimeSeason = "spring"
	SeasonSummer AnimeSeason = "summer"
	SeasonFall   AnimeSeason = "fall"
	SeasonWinter AnimeSeason = "winter"
)

type Anime struct {
	MalId          int         `json:"mal_id"`
	Url            string      `json:"url"`
	Images         AnimeImages `json:"images"`
	Trailer        Trailer     `json:"trailer"`
	Approved       bool        `json:"approved"`
	Titles         []Title     `json:"titles"`
	Type           AnimeType   `json:"type"`
	Source         string      `json:"source"`
	Episodes       int         `json:"episodes"`
	Status         AnimeStatus `json:"status"`
	Airing         bool        `json:"airing"`
	Aired          Aired       `json:"aired"`
	Duration       string      `json:"duration"`
	Rating         AnimeRating `json:"rating"`
	Score          float32     `json:"score"`
	ScoredBy       int         `json:"scored_by"`
	Rank           int         `json:"rank"`
	Popularity     int         `json:"popularity"`
	Members        int         `json:"members"`
	Favorites      int         `json:"favorites"`
	Synopsis       string      `json:"synopsis"`
	Background     string      `json:"background"`
	Season         AnimeSeason `json:"season"`
	Year           int         `json:"year"`
	Broadcast      Broadcast   `json:"broadcast"`
	Producers      []Reference `json:"producers"`
	Licensors      []Reference `json:"licensors"`
	Studios        []Reference `json:"studios"`
	Genres         []Reference `json:"genres"`
	ExplicitGenres []Reference `json:"explicit_genres"`
	Themes         []Reference `json:"themes"`
	Demographics   []Reference `json:"demographics"`
}

type AnimeImages struct {
	JPG  AnimeImageSet `json:"jpg"`
	WebP AnimeImageSet `json:"webp"`
}

type AnimeImageSet struct {
	ImageURL      string `json:"image_url"`
	SmallImageURL string `json:"small_image_url"`
	LargeImageURL string `json:"large_image_url"`
}

type Trailer struct {
	YoutubeID string `json:"youtube_id"`
	URL       string `json:"url"`
	EmbedURL  string `json:"embed_url"`
}

type Title struct {
	Type  string `json:"type"`
	Title string `json:"title"`
}

type Aired struct {
	From string `json:"from"`
	To   string `json:"to"`
	Prop struct {
		From   Date   `json:"from"`
		To     Date   `json:"to"`
		String string `json:"string"`
	} `json:"prop"` // idk why it's called prop
}

type Date struct {
	Day   int `json:"day"`
	Month int `json:"month"`
	Year  int `json:"year"`
}

type Broadcast struct {
	Day      string `json:"day"`
	Time     string `json:"time"`
	Timezone string `json:"timezone"`
	String   string `json:"string"`
}

type Reference struct {
	MalId int    `json:"mal_id"`
	Type  string `json:"type"`
	Name  string `json:"name"`
	URL   string `json:"url"`
}

type Relation struct {
	Relation string    `json:"relation"`
	Entry    Reference `json:"entry"`
}

type Theme struct {
	Openings []string `json:"openings"`
	Endings  []string `json:"endings"`
}

type ExternalSource struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type AnimeCharacter struct {
	Character   Character    `json:"character"`
	Role        string       `json:"role"`
	VoiceActors []VoiceActor `json:"voice_actors"`
}

type VoiceActor struct {
	Person   Person `json:"person"`
	Language string `json:"language"`
}

type Person struct {
	MalId  int    `json:"mal_id"`
	URL    string `json:"url"`
	Images Image  `json:"images"`
	Name   string `json:"name"`
}

type Image struct {
	JPG struct {
		URL string `json:"image_url"`
	} `json:"jpg"`
}

type Staff struct {
	Person    Person   `json:"person"`
	Positions []string `json:"positions"`
}

type Episode struct {
	MalId         int     `json:"mal_id"`
	URL           string  `json:"url"`
	Title         string  `json:"title"`
	TitleJapanese string  `json:"title_japanese"`
	TitleRomanji  string  `json:"title_romanji"`
	Aired         string  `json:"aired"`
	Score         float32 `json:"score"`
	Filler        bool    `json:"filler"`
	Recap         bool    `json:"recap"`
	ForumURL      string  `json:"forum_url"`
	Synopsis      string  `json:"synopsis"`
}

type News struct {
	MalId          int    `json:"mal_id"`
	URL            string `json:"url"`
	Title          string `json:"title"`
	Date           string `json:"date"`
	AuthorUsername string `json:"author_username"`
	AuthorURL      string `json:"author_url"`
	ForumURL       string `json:"forum_url"`
	Images         Image  `json:"images"`
	Comments       int    `json:"comments"`
	Excerpt        string `json:"excerpt"`
}

func formAnimeEndpoint(paths ...string) string {
	url_path := "anime"

	for _, value := range paths {
		url_path = path.Join(url_path, value)
	}

	return url_path
}

func (c *Client) AnimeById(id string) (*Anime, error) {
	url_path := formAnimeEndpoint(id, "")

	var resp struct {
		Data Anime `json:"data"`
	}

	err := c.get(url_path, nil, &resp)
	if err != nil {
		return nil, err
	}

	return &resp.Data, nil
}

func (c *Client) AnimeCharacters(id string) (*[]AnimeCharacter, error) {
	url_path := formAnimeEndpoint(id, "characters")

	var resp struct {
		Data []AnimeCharacter `json:"data"`
	}

	err := c.get(url_path, nil, &resp)
	if err != nil {
		return nil, err
	}

	return &resp.Data, nil
}

func (c *Client) AnimeStaff(id string) (*[]Staff, error) {
	url_path := formAnimeEndpoint(id, "staff")

	var resp struct {
		Data []Staff `json:"data"`
	}

	err := c.get(url_path, nil, &resp)
	if err != nil {
		return nil, err
	}

	return &resp.Data, nil
}

func (c *Client) AnimeEpisodes(id string) (*[]Episode, error) {
	url_path := formAnimeEndpoint(id, "episodes")

	var resp struct {
		Data []Episode `json:"data"`
	}

	err := c.get(url_path, nil, &resp)
	if err != nil {
		return nil, err
	}

	return &resp.Data, nil
}

func (c *Client) AnimeEpisode(id string, episode string) (*Episode, error) {
	url_path := formAnimeEndpoint(id, "episodes", episode)

	var resp struct {
		Data Episode `json:"data"`
	}

	err := c.get(url_path, nil, &resp)
	if err != nil {
		return nil, err
	}

	return &resp.Data, nil
}

func (c *Client) AnimeNews(id string) (*[]News, error) {
	url_path := formAnimeEndpoint(id, "news")

	var resp struct {
		Data []News `json:"data"`
	}

	err := c.get(url_path, nil, &resp)
	if err != nil {
		return nil, err
	}

	return &resp.Data, nil
}
