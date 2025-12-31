package main

// might use full here idk
// this is just getCharacterById so far
type Character struct {
	MalID     int         `json:"mal_id"`
	URL       string      `json:"url"`
	Images    AnimeImages `json:"images"`
	Name      string      `json:"name"`
	NameKanji string      `json:"name_kanji"`
	Nicknames []string    `json:"nicknames"`
	Favorites int         `json:"favorites"`
	About     string      `json:"about"`
}
