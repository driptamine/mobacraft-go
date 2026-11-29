package hub

import "math/rand/v2"

// TeamMode determines who assigns seats in a lobby.
type TeamMode string

const (
	PlayerSetTeams TeamMode = "player_set"
	RandomTeams    TeamMode = "random"
)

func teamName(team int) string {
	if team == 2 {
		return "Red"
	}
	return "Blue"
}

func (lobby *Lobby) teamCounts() [3]int {
	var counts [3]int
	for _, player := range lobby.Players {
		counts[player.Team]++
	}
	return counts
}

func balancedTeam(counts [3]int, randomTie bool) int {
	if counts[2] < counts[1] || (randomTie && counts[2] == counts[1] && rand.IntN(2) == 1) {
		return 2
	}
	return 1
}

func (lobby *Lobby) joinTeam(preferred *string) int {
	counts := lobby.teamCounts()
	if lobby.TeamMode == RandomTeams {
		return balancedTeam(counts, true)
	}
	if preferred != nil {
		for _, team := range []int{1, 2} {
			if *preferred == teamName(team) && (!lobby.room.dota || counts[team] == 0) {
				return team
			}
		}
	}
	return balancedTeam(counts, false)
}

// setPlayerTeam is called while holding the hub lock.
func (lobby *Lobby) setPlayerTeam(client *Client, team int) string {
	if lobby.Started {
		return "game already started"
	}
	if lobby.TeamMode == RandomTeams {
		return "teams are assigned randomly"
	}
	room := lobby.room
	room.mutex.Lock()
	if room.clients[client.PlayerID] != client {
		room.mutex.Unlock()
		return "not a member"
	}
	for index := range lobby.Players {
		player := &lobby.Players[index]
		if player.PlayerID != client.PlayerID {
			continue
		}
		if player.Team == team {
			room.mutex.Unlock()
			return ""
		}
		if room.dota && lobby.teamCounts()[team] > 0 {
			room.mutex.Unlock()
			return "team is full"
		}
		player.Team = team
		client.Team = teamName(team)
		if !room.dota {
			room.world.RemovePlayerSquads(client.PlayerID)
			room.world.SpawnLobbySeat(client.Team, client.PlayerID, client.Faction, lobby.Map)
		}
		room.mutex.Unlock()
		room.SendSession(client)
		return ""
	}
	room.mutex.Unlock()
	return "not a member"
}
