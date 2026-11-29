package hub

import (
	"encoding/json"
	"testing"

	"grimcraft-go/internal/protocol"
)

func TestPlayerSetTeams(test *testing.T) {
	game := NewHub()
	if len(game.List()) != 0 {
		test.Fatal("unexpected starter lobby")
	}
	lobby := game.CreateLobbyWithTeams("Manual", "Arena", 4, PlayerSetTeams)
	first, _, err := game.Join(lobby.ID, nil, "first", "Orks")
	if err != nil {
		test.Fatal(err)
	}
	second, _, err := game.Join(lobby.ID, nil, "second", "Tau")
	if err != nil {
		test.Fatal(err)
	}
	change := map[string]any{"SetLobbyTeam": map[string]any{"team": float64(2)}}
	if handled, ok, reason := game.HandleLobbyCommand(lobby.ID, first, change); !handled || !ok {
		test.Fatal(reason)
	}
	if first.Team != "Red" || game.List()[0].Players[0].Team != 2 {
		test.Fatal("the selected team was not saved")
	}
	foundSession := false
	for len(first.Out) > 0 {
		var message protocol.ServerMessage
		if err := json.Unmarshal(<-first.Out, &message); err != nil {
			test.Fatal(err)
		}
		if message.Session != nil && message.Session.PlayerID == first.PlayerID && message.Session.Team == "Red" {
			foundSession = true
		}
	}
	if !foundSession {
		test.Fatal("player did not receive the updated team")
	}
	var positions = map[protocol.Vec3]bool{}
	for _, building := range lobby.room.world.Buildings {
		if building.Team != "Red" || positions[building.Pos] {
			test.Fatal("the players did not get distinct bases on their selected team")
		}
		positions[building.Pos] = true
	}
	if len(positions) != 2 {
		test.Fatal("team change duplicated or lost a base")
	}
	if _, ok, reason := game.HandleLobbyCommand(lobby.ID, second, map[string]any{"SetLobbyTeam": map[string]any{"team": float64(1)}}); !ok {
		test.Fatal(reason)
	}
	if _, ok, reason := game.HandleLobbyCommand(lobby.ID, first, map[string]any{"StartGame": map[string]any{}}); !ok {
		test.Fatal(reason)
	}
	if _, ok, _ := game.HandleLobbyCommand(lobby.ID, first, change); ok {
		test.Fatal("team change was accepted after match start")
	}
}

func TestRandomTeams(test *testing.T) {
	game := NewHub()
	lobby := game.CreateLobbyWithTeams("Random", "Arena", 4, RandomTeams)
	first, _, err := game.Join(lobby.ID, nil, "first", "")
	if err != nil {
		test.Fatal(err)
	}
	second, _, err := game.Join(lobby.ID, &first.Team, "second", "")
	if err != nil {
		test.Fatal(err)
	}
	if first.Team == second.Team {
		test.Fatal("join preference overrode random team assignment")
	}
	change := map[string]any{"SetLobbyTeam": map[string]any{"team": float64(2)}}
	if _, ok, _ := game.HandleLobbyCommand(lobby.ID, first, change); ok {
		test.Fatal("random lobby accepted a team change")
	}
	game.Leave(lobby.ID, second)
	slot := lobby.Players[0]
	start := map[string]any{"StartGame": map[string]any{"computers": []map[string]any{{"team": slot.Team}}}}
	if _, ok, reason := game.HandleLobbyCommand(lobby.ID, first, start); !ok {
		test.Fatal(reason)
	}
	if lobby.Players[1].Team == slot.Team {
		test.Fatal("random mode did not assign the computer to the opposing team")
	}
}

func TestDotaManualTeamChangesRequireAnOpenSide(test *testing.T) {
	game := NewHub()
	lobby := game.CreateLobbyWithTeams("Dota", "Dota 2", 2, PlayerSetTeams)
	first, _, err := game.Join(lobby.ID, nil, "first", "")
	if err != nil {
		test.Fatal(err)
	}
	change := map[string]any{"SetLobbyTeam": map[string]any{"team": float64(2)}}
	if _, ok, reason := game.HandleLobbyCommand(lobby.ID, first, change); !ok {
		test.Fatal(reason)
	}
	second, _, err := game.Join(lobby.ID, &first.Team, "second", "")
	if err != nil {
		test.Fatal(err)
	}
	if second.Team != "Blue" {
		test.Fatal("the occupied side is only for one player")
	}
	if _, ok, _ := game.HandleLobbyCommand(lobby.ID, second, change); ok {
		test.Fatal("occupied side accepted a second player")
	}
}
