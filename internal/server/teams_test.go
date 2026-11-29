package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"grimcraft-go/internal/hub"
)

func TestCreateLobbyTeamMode(test *testing.T) {
	handler := API(hub.NewHub())
	for _, scenario := range []struct {
		input  string
		mode   hub.TeamMode
		status int
	}{
		{`{"name":"Manual","map":"Arena"}`, hub.PlayerSetTeams, http.StatusCreated},
		{`{"name":"Random","map":"Arena","team_mode":"random"}`, hub.RandomTeams, http.StatusCreated},
		{`{"name":"Invalid","map":"Arena","team_mode":"invalid"}`, "", http.StatusBadRequest},
	} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/lobbies", strings.NewReader(scenario.input)))
		if response.Code != scenario.status {
			test.Fatalf("%s: got %d, want %d", scenario.input, response.Code, scenario.status)
		}
		if scenario.status == http.StatusCreated {
			var lobby hub.Lobby
			if err := json.Unmarshal(response.Body.Bytes(), &lobby); err != nil || lobby.TeamMode != scenario.mode {
				test.Fatalf("team mode = %q, want %q (decode: %v)", lobby.TeamMode, scenario.mode, err)
			}
		}
	}
}
