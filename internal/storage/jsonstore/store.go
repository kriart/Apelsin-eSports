package jsonstore

import (
	"encoding/json"
	"os"
	"strings"

	"apelsin-esports/internal/domain"
)

func Load(path string) (domain.SiteData, error) {
	file, err := os.Open(path)
	if err != nil {
		return domain.SiteData{}, err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	decoder.UseNumber()

	var data domain.SiteData
	if err := decoder.Decode(&data); err != nil {
		return domain.SiteData{}, err
	}

	normalizeSiteData(&data)
	return data, nil
}

func normalizeSiteData(data *domain.SiteData) {
	games := []domain.Game{
		{ID: 1, Slug: "cs2", Name: "CS2"},
		{ID: 2, Slug: "dota2", Name: "Dota 2"},
		{ID: 3, Slug: "rl", Name: "Rocket League"},
	}
	if len(data.Games) == 0 {
		data.Games = games
	}

	if len(data.Teams) == 0 {
		data.Teams = []domain.Team{
			{ID: 1, GameID: 1, Game: "cs2", Name: "Апельсин eSports CS2", Description: "Основной состав по Counter-Strike 2."},
			{ID: 2, GameID: 2, Game: "dota2", Name: "Апельсин eSports Dota 2", Description: "Основной состав по Dota 2."},
			{ID: 3, GameID: 3, Game: "rl", Name: "Апельсин eSports Rocket League", Description: "Основной состав по Rocket League."},
		}
	}

	teamByGame := make(map[string]domain.Team, len(data.Teams))
	for _, team := range data.Teams {
		teamByGame[team.Game] = team
	}

	for index := range data.Players {
		player := &data.Players[index]
		if player.ID == 0 {
			player.ID = index + 1
		}
		if player.Social == nil {
			player.Social = map[string]string{}
		}
		if team, ok := teamByGame[strings.TrimSpace(player.Game)]; ok {
			player.TeamID = team.ID
			player.TeamName = team.Name
		}
	}

	for index := range data.Matches {
		match := &data.Matches[index]
		if team, ok := teamByGame[strings.TrimSpace(match.Game)]; ok {
			match.TeamID = team.ID
		}
	}

	for index := range data.History {
		item := &data.History[index]
		if item.ID == 0 {
			item.ID = index + 1
		}
		if strings.TrimSpace(item.Title) == "" {
			item.Title = item.Event
		}
	}
}
