package main

import (
	"fmt"
	"math"
	"os"
	"strings"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"
)

type RosterFormatter struct {
	Header      table.Row
	GenerateRow func(id int, p Player) table.Row
}

var rosterFormatters = map[RosterView]RosterFormatter{
	ViewAll: {
		Header: table.Row{
			"ID",
			"Name",
			"Townhall",
			"Hero sum",
			"Equip sum",
			"Lab updates",
			"CW stars",
			"CWL stars",
			"Donations",
			"Clan Games points",
			"Capital contributions",
		},
		GenerateRow: func(id int, p Player) table.Row {
			return table.Row{
				id,
				lockAndSanitize(p.Name),
				p.TownHall,
				p.HeroSum,
				p.EquipmentSum,
				p.LabUpdates,
				p.WarStars,
				p.WarLeagueStars,
				p.Donations,
				p.ClanGamesPoints,
				p.ClanCapitalContributions,
			}
		},
	},
	ViewProgression: {
		Header: table.Row{
			"ID",
			"Name",
			"Townhall",
			"Hero sum",
			"Equip sum",
			"Lab updates",
			"Progress score",
		},
		GenerateRow: func(id int, p Player) table.Row {
			return table.Row{
				id,
				lockAndSanitize(p.Name),
				p.TownHall,
				p.HeroSum,
				p.EquipmentSum,
				p.LabUpdates,
				math.Round(p.Score(false)),
			}
		},
	},
	ViewActivity: {
		Header: table.Row{
			"ID",
			"Name",
			"Townhall",
			"CW stars",
			"CWL stars",
			"Donations",
			"Clan Games points",
			"Capital contributions",
		},
		GenerateRow: func(id int, p Player) table.Row {
			return table.Row{
				id,
				lockAndSanitize(p.Name),
				p.TownHall,
				p.WarStars,
				p.WarLeagueStars,
				p.Donations,
				p.ClanGamesPoints,
				p.ClanCapitalContributions,
			}
		},
	},
}

func RenderRoster(players []Player, view RosterView, diffMsg string) {
	formatter := rosterFormatters[view]

	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.AppendHeader(formatter.Header)

	totalScore := 0.0
	for i, player := range players {
		t.AppendRow(formatter.GenerateRow(i+1, player))
		totalScore += player.Score(false)
	}

	fmt.Print(diffMsg)

	t.Render()

	if view == ViewProgression && len(players) != 0 {
		fmt.Printf("Avg clan progression score: %.2f\n", totalScore/float64(len(players)))
	}
}
func RenderCWLGroup(clans []ScoredCWLClan) {
	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.AppendHeader(table.Row{
		"Rank",
		"Name",
		"Stars",
		"Attacks",
		"Stars/atk",
		"Score",
		"Listed",
		"Present",
		"Tag",
	})
	t.SetColumnConfigs([]table.ColumnConfig{
		{
			Name:  "Stars/atk",
			Align: text.AlignRight,
		},
	})

	for _, clan := range clans {
		avgStars := 0.0
		if clan.Attacks > 0 {
			avgStars = float64(clan.Stars) / float64(clan.Attacks)
		}
		t.AppendRow(table.Row{
			clan.Rank,
			lockAndSanitize(clan.Name),
			clan.Stars + clan.WinStars,
			clan.Attacks,
			fmt.Sprintf("%.2f", avgStars),
			math.Round(clan.Score),
			len(clan.ListedMembers),
			len(clan.PresentMembers),
			clan.Tag,
		})
	}

	t.Render()
}
func RenderCWLLayout(clans []WarClanLayout, day int, ownTag, enemyTag string) {
	fmt.Printf("=== DAY %d ===\n", day)

	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.AppendHeader(table.Row{
		"Clan",
		"<11",
		"11",
		"12",
		"13",
		"14",
		"15",
		"16",
		"17",
		"18",
		"19",
		"Sum",
		"Tag",
	})
	t.SetColumnConfigs([]table.ColumnConfig{
		{Name: "Tag", Hidden: true},
	})

	for _, clan := range clans {
		row := make(table.Row, 0, len(clan.THs)+2)
		row = append(row, lockAndSanitize(clan.Name))
		for _, count := range clan.THs {
			row = append(row, count)
		}
		row = append(row, clan.THSum, clan.Tag)
		t.AppendRow(row)
	}

	t.SetRowPainter(func(row table.Row) text.Colors {
		tag, ok := row[len(row)-1].(string)
		if !ok {
			return nil
		}

		switch tag {
		case ownTag:
			return text.Colors{text.BgGreen, text.Bold}
		case enemyTag:
			return text.Colors{text.BgRed, text.Bold}
		default:
			return nil
		}
	})

	t.Render()
}

func lockAndSanitize(name string) string {
	sanitized := strings.ReplaceAll(name, "\ufe0f", "")
	return "\u200e" + sanitized + "\u200e"
}
