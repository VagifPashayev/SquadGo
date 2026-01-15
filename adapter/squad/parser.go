package squad

import (
	"bufio"
	"encoding/json"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/VagifPashayev/squadgo/model"
)

var (
	chatMessagePattern    = regexp.MustCompile(`\[(ChatAll|ChatTeam|ChatSquad|ChatAdmin)] \[Online IDs:EOS: ([0-9a-f]{32}) steam: (\d{17})] (.+?) : (.*)`)
	listPlayersPattern    = regexp.MustCompile(`ID: ([0-9]+) \| Online IDs: EOS: ([0-9a-f]{32}) steam: (\d{17}) \| Name: (.+) \| Team ID: ([0-9]+) \| Squad ID: ([0-9]+|N/A) \| Is Leader: (True|False) \| Role: ([A-Za-z0-9_]*)\b`)
	listSquadsPattern     = regexp.MustCompile(`ID: ([0-9]+) \| Name: (.+) \| Size: ([0-9]+) \| Locked: (True|False) \| Creator Name: (.+) \| Creator Online IDs: EOS: ([0-9a-f]{32}) steam: (\d{17})`)
	listSquadsTeamPattern = regexp.MustCompile(`Team ID: (1|2) \((.+)\)`)
	currentMapPattern     = regexp.MustCompile(`^Current level is (.*), layer is (.*)$`)
	nextMapPattern        = regexp.MustCompile(`^Next level is (.*), layer is (.*)$`)
)

func parseChatMessage(body string, now time.Time) (model.ChatMessage, bool) {
	match := chatMessagePattern.FindStringSubmatch(body)
	if len(match) != 6 {
		return model.ChatMessage{}, false
	}
	return model.ChatMessage{
		SteamID: match[3],
		Name:    match[4],
		Channel: match[1],
		Text:    match[5],
		SentAt:  now,
	}, true
}

func parsePlayersSnapshot(body string, now time.Time) model.PlayersSnapshot {
	players := make([]model.Player, 0)
	scanner := bufio.NewScanner(strings.NewReader(body))
	for scanner.Scan() {
		line := scanner.Text()
		match := listPlayersPattern.FindStringSubmatch(line)
		if len(match) != 9 {
			continue
		}
		squadID := match[6]
		if squadID == "N/A" {
			squadID = ""
		}
		players = append(players, model.Player{
			PlayerID: match[1],
			EOSID:    match[2],
			SteamID:  match[3],
			Name:     match[4],
			TeamID:   match[5],
			SquadID:  squadID,
			IsLeader: match[7] == "True",
			Role:     match[8],
		})
	}
	return model.PlayersSnapshot{Players: players, CapturedAt: now}
}

func parseSquadsSnapshot(body string, now time.Time) model.SquadsSnapshot {
	squads := make([]model.Squad, 0)
	var teamID, teamName string
	scanner := bufio.NewScanner(strings.NewReader(body))
	for scanner.Scan() {
		line := scanner.Text()
		if match := listSquadsTeamPattern.FindStringSubmatch(line); len(match) == 3 {
			teamID = match[1]
			teamName = match[2]
			continue
		}
		match := listSquadsPattern.FindStringSubmatch(line)
		if len(match) != 8 {
			continue
		}
		squads = append(squads, model.Squad{
			SquadID:        match[1],
			SquadName:      match[2],
			Size:           match[3],
			Locked:         match[4],
			CreatorName:    match[5],
			CreatorEOSID:   match[6],
			CreatorSteamID: match[7],
			TeamID:         teamID,
			TeamName:       teamName,
		})
	}
	return model.SquadsSnapshot{Squads: squads, CapturedAt: now}
}

func parseCurrentMap(body string, now time.Time) model.CurrentMap {
	match := currentMapPattern.FindStringSubmatch(body)
	if len(match) != 3 {
		return model.CurrentMap{CapturedAt: now}
	}
	return model.CurrentMap{Level: match[1], Layer: match[2], CapturedAt: now}
}

func parseNextMap(body string, now time.Time) model.NextMap {
	match := nextMapPattern.FindStringSubmatch(body)
	if len(match) != 3 {
		return model.NextMap{CapturedAt: now}
	}
	layer := match[2]
	if layer == "To be voted" {
		layer = ""
	}
	return model.NextMap{Level: match[1], Layer: layer, CapturedAt: now}
}

func parseServerInfo(body string, now time.Time) (model.ServerInfo, error) {
	raw := make(map[string]any)
	if err := json.Unmarshal([]byte(body), &raw); err != nil {
		return model.ServerInfo{}, err
	}
	currentLayer := getString(raw, "MapName_s")
	return model.ServerInfo{
		ServerName:       getString(raw, "ServerName_s"),
		MaxPlayers:       getInt(raw, "MaxPlayers"),
		PublicQueueLimit: getInt(raw, "PublicQueueLimit_I"),
		ReserveSlots:     getInt(raw, "PlayerReserveCount_I"),
		PlayerCount:      getInt(raw, "PlayerCount_I"),
		A2SPlayerCount:   getInt(raw, "PlayerCount_I"),
		PublicQueue:      getInt(raw, "PublicQueue_I"),
		ReserveQueue:     getInt(raw, "ReservedQueue_I"),
		CurrentLayer:     currentLayer,
		NextLayer:        getString(raw, "NextLayer_s"),
		TeamOne:          strings.ReplaceAll(getString(raw, "TeamOne_s"), currentLayer, ""),
		TeamTwo:          strings.ReplaceAll(getString(raw, "TeamTwo_s"), currentLayer, ""),
		MatchTimeout:     getInt(raw, "MatchTimeout_d"),
		MatchStartTime:   getInt(raw, "PLAYTIME_I"),
		GameVersion:      getString(raw, "GameVersion_s"),
		CapturedAt:       now,
	}, nil
}

func readPackets(buffer []byte) (packets []packet, rest []byte, err error) {
	rest = buffer
	for len(rest) >= 7 {
		current, next, ok, readErr := decodePacket(rest)
		if readErr != nil {
			return nil, nil, readErr
		}
		if !ok {
			return packets, rest, nil
		}
		packets = append(packets, current)
		rest = next
	}
	return packets, rest, nil
}

func readFrom(conn io.Reader, buffer []byte) ([]byte, []packet, error) {
	chunk := make([]byte, 4096)
	n, err := conn.Read(chunk)
	if err != nil {
		return buffer, nil, err
	}
	next := append(buffer, chunk[:n]...)
	packets, rest, err := readPackets(next)
	if err != nil {
		return nil, nil, err
	}
	return rest, packets, nil
}

func getString(data map[string]any, key string) string {
	raw, ok := data[key]
	if !ok || raw == nil {
		return ""
	}
	switch v := raw.(type) {
	case string:
		return v
	case float64:
		return strconv.FormatInt(int64(v), 10)
	default:
		return ""
	}
}

func getInt(data map[string]any, key string) int {
	raw, ok := data[key]
	if !ok || raw == nil {
		return 0
	}
	switch v := raw.(type) {
	case float64:
		return int(v)
	case string:
		n, _ := strconv.Atoi(v)
		return n
	default:
		return 0
	}
}
