package main

import "fmt"

func main() {
	client := New()

	anime, err := client.AnimeCharacters(1)
	if err != nil {
		_ = fmt.Errorf("%s", err)
	}

	fmt.Print(anime)
}
