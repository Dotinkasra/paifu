package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

type cityPlayer struct {
	ID       int64  `json:"userId"`
	Name     string `json:"nickname"`
	Position int    `json:"position"`
}

type cityEvent struct {
	Type int             `json:"eventType"`
	User int64           `json:"userId"`
	Data json.RawMessage `json:"data"`
}

type cityRound struct {
	Players []cityPlayer `json:"players"`
	Events  []cityEvent  `json:"handEventRecord"`
}

type cityWinDetail struct {
	ID     int64 `json:"user_id"`
	Ura    []int `json:"li_bao_card"`
	Points int   `json:"all_point"`
	Fu     int   `json:"all_fu"`
	Fan    int   `json:"all_fang_num"`
	Yakus  []struct {
		ID  int `json:"fang_type"`
		Fan int `json:"fang_num"`
	} `json:"fang_info"`
}

var cityYakuNames = strings.Fields("立直 門前清自摸和 一発 嶺上開花 海底摸月 河底撈魚 槍槓 役牌中 役牌發 役牌白 場風牌 自風牌 一盃口 平和 断么九 両立直 対々和 七対子 三暗刻 三槓子 混老頭 混全帯么九 一気通貫 三色同順 小三元 三色同刻 純全帯么九 混一色 二盃口 清一色 流し満貫 天和 地和 人和 国士無双 国士無双１３面 九蓮宝燈 純正九蓮宝燈 四暗刻 四暗刻単騎 四槓子 清老頭 字一色 大四喜 小四喜 大三元 緑一色 緑一色 八連荘 赤ドラ ドラ 裏ドラ")

type cityEventData struct {
	Hand    []int `json:"hand_cards"`
	Dealer  int   `json:"dealer_pos"`
	Wind    int   `json:"quan_feng"`
	Kyoku   int   `json:"chang_ci"`
	Honba   int   `json:"ben_chang_num"`
	Kyotaku int   `json:"li_zhi_bang_num"`
	Dora    int   `json:"bao_pai_card"`
	Users   []struct {
		ID     int64 `json:"user_id"`
		Points int   `json:"hand_points"`
	} `json:"user_info_list"`
	Draw       int             `json:"in_card"`
	Action     int             `json:"action"`
	Card       int             `json:"card"`
	Group      []int           `json:"group_cards"`
	Reach      bool            `json:"is_li_zhi"`
	Move       []int           `json:"move_cards_pos"`
	Tsumogiri  bool            `json:"robot_tsumogiri"`
	Indicators []int           `json:"cards"`
	End        *int            `json:"end_type"`
	Wins       []cityWinDetail `json:"win_info"`
	Profit     []struct {
		ID     int64 `json:"user_id"`
		Points *int  `json:"user_point"`
	} `json:"user_profit"`
}

func (e cityEvent) decode() (cityEventData, error) {
	var data cityEventData
	raw := e.Data
	if len(raw) != 0 && raw[0] == '"' {
		var embedded string
		if err := json.Unmarshal(raw, &embedded); err != nil {
			return data, err
		}
		raw = []byte(embedded)
	}
	return data, json.Unmarshal(raw, &data)
}

type mjaiEvent map[string]any

func cityTile(code int) (string, error) {
	base := code & 255
	red := code&256 != 0
	for suit, offset := range []int{0, 16, 32} {
		n := base - offset
		if n >= 1 && n <= 9 && code & ^511 == 0 && (!red || n == 5) {
			tile := fmt.Sprintf("%d%c", n, "psm"[suit])
			if red {
				tile += "r"
			}
			return tile, nil
		}
	}
	for i, honor := range []int{49, 65, 81, 97, 113, 129, 145} {
		if code == honor {
			return string("ESWNPFC"[i]), nil
		}
	}
	return "", fmt.Errorf("unknown tile code %d", code)
}

func cityTiles(codes []int) ([]string, error) {
	tiles := make([]string, len(codes))
	for i, code := range codes {
		tile, err := cityTile(code)
		if err != nil {
			return nil, err
		}
		tiles[i] = tile
	}
	return tiles, nil
}

func cityMJAI(raw []byte) ([]byte, error) {
	var replay struct {
		Players int         `json:"playerCount"`
		Rounds  []cityRound `json:"handRecord"`
	}
	if json.Unmarshal(raw, &replay) != nil || len(replay.Rounds) == 0 || (replay.Players != 4 && replay.Players != 3) {
		return nil, fail(8, "Expected a Riichi City replay with three or four players.")
	}
	first := replay.Rounds[0]
	if len(first.Events) == 0 || first.Events[0].Type != 1 {
		return nil, fail(8, "Missing the first Riichi City deal.")
	}
	deal, err := first.Events[0].decode()
	if err != nil || deal.Dealer < 0 || deal.Dealer >= replay.Players || deal.Kyoku < 1 || deal.Kyoku > replay.Players {
		return nil, fail(8, "Invalid first Riichi City deal.")
	}
	seats := make(map[int64]int, replay.Players)
	names := make([]string, replay.Players)
	positions := make([]bool, replay.Players)
	east := (deal.Dealer - deal.Kyoku + 1 + replay.Players) % replay.Players
	for _, player := range first.Players {
		if player.Position < 0 || player.Position >= len(names) || positions[player.Position] || player.ID == 0 {
			return nil, fail(8, "Invalid Riichi City player list.")
		}
		positions[player.Position] = true
		seat := (player.Position - east + len(names)) % len(names)
		seats[player.ID] = seat
		names[seat] = player.Name
	}
	if len(seats) != len(names) {
		return nil, fail(8, "Missing Riichi City players.")
	}
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.Encode(mjaiEvent{"type": "start_game", "names": names})
	var final []int
	for i, hand := range replay.Rounds {
		final, err = convertCityRound(encoder, seats, east, hand)
		if err != nil {
			return nil, fail(8, "Riichi City round %d: %v", i+1, err)
		}
	}
	encoder.Encode(mjaiEvent{"type": "end_game", "scores": final})
	return buf.Bytes(), nil
}

func convertCityRound(out *json.Encoder, seats map[int64]int, east int, hand cityRound) ([]int, error) {
	n := len(seats)
	if len(hand.Events) < n {
		return nil, fmt.Errorf("missing deal")
	}
	hands := make([][]string, n)
	scores := make([]int, n)
	var start cityEventData
	var initialDraw string
	for i, event := range hand.Events[:n] {
		seat, ok := seats[event.User]
		data, err := event.decode()
		if !ok || err != nil || event.Type != 1 || hands[seat] != nil {
			return nil, fmt.Errorf("invalid deal event %d", i+1)
		}
		if i == 0 {
			start = data
		}
		tiles, err := cityTiles(data.Hand)
		if err != nil {
			return nil, err
		}
		oya := (start.Dealer - east + n) % n
		// The dealer's extra tile is appended to the initial hand in place of a separate draw.
		if len(tiles) == 14 && seat == oya {
			initialDraw = tiles[13]
			tiles = tiles[:13]
		}
		if len(tiles) != 13 {
			return nil, fmt.Errorf("seat %d has %d starting tiles", seat, len(tiles))
		}
		hands[seat] = tiles
	}
	if len(start.Users) != n || start.Kyoku < 1 || start.Kyoku > n || start.Dealer < 0 || start.Dealer >= n || (start.Dealer-east+n)%n != start.Kyoku-1 {
		return nil, fmt.Errorf("invalid round seats")
	}
	seen := make([]bool, n)
	for _, user := range start.Users {
		seat, ok := seats[user.ID]
		if !ok || seen[seat] {
			return nil, fmt.Errorf("invalid opening scores")
		}
		seen[seat] = true
		scores[seat] = user.Points
	}
	wind, err := cityTile(start.Wind)
	if err != nil || len(wind) != 1 || !bytes.ContainsRune([]byte("ESWN"), rune(wind[0])) {
		return nil, fmt.Errorf("invalid round wind")
	}
	dora, err := cityTile(start.Dora)
	if err != nil {
		return nil, err
	}
	oya := start.Kyoku - 1
	out.Encode(mjaiEvent{"type": "start_kyoku", "bakaze": wind, "kyoku": start.Kyoku, "honba": start.Honba, "kyotaku": start.Kyotaku, "oya": oya, "dora_marker": dora, "scores": scores, "tehais": hands})
	drawn := make([]string, n)
	if initialDraw != "" {
		drawn[oya] = initialDraw
		out.Encode(mjaiEvent{"type": "tsumo", "actor": oya, "pai": initialDraw})
	}
	var indicators []string
	meldCount := make([]int, n)
	pons := make([]map[string][]string, n)
	for seat := range pons {
		pons[seat] = make(map[string][]string)
	}
	lastDiscard, kanActor, pendingReach := -1, -1, -1
	var lastTile, kanTile string
	type win struct {
		actor, target int
		tile          string
	}
	var wins []win
	for _, event := range hand.Events[n:] {
		switch event.Type {
		case 3, 8, 9, 11: // Action offers and informational notifications.
			continue
		case 2, 4, 5, 7:
		default:
			return nil, fmt.Errorf("unsupported event type %d", event.Type)
		}
		data, err := event.decode()
		if err != nil {
			return nil, fmt.Errorf("invalid event data of type %d", event.Type)
		}
		seat, known := seats[event.User]
		if (event.Type == 2 || event.Type == 4) && !known {
			return nil, fmt.Errorf("unknown event player")
		}
		if pendingReach >= 0 && (event.Type == 2 || (event.Type == 4 && data.Action != 7) || (event.Type == 5 && data.End != nil && *data.End != 0)) {
			out.Encode(mjaiEvent{"type": "reach_accepted", "actor": pendingReach})
			scores[pendingReach] -= 1000
			pendingReach = -1
		}
		switch event.Type {
		case 2:
			if data.Draw == 0 {
				continue
			}
			tile, err := cityTile(data.Draw)
			if err != nil {
				return nil, err
			}
			drawn[seat] = tile
			kanActor = -1
			out.Encode(mjaiEvent{"type": "tsumo", "actor": seat, "pai": tile})
		case 4:
			if data.Action == 12 { // Nine terminals, settled by the following end event.
				continue
			}
			tile, err := cityTile(data.Card)
			if err != nil {
				return nil, err
			}
			var action mjaiEvent
			switch data.Action {
			case 11:
				if data.Reach {
					out.Encode(mjaiEvent{"type": "reach", "actor": seat})
					pendingReach = seat
				}
				tsumogiri := drawn[seat] == tile && (data.Tsumogiri || len(data.Move) == 0 || data.Move[0] == 14-3*meldCount[seat])
				action = mjaiEvent{"type": "dahai", "actor": seat, "pai": tile, "tsumogiri": tsumogiri}
				drawn[seat] = ""
				lastDiscard, lastTile = seat, tile
				kanActor = -1
			case 2, 3, 4, 5, 6, 8, 9:
				consumed, err := cityTiles(data.Group)
				if err != nil {
					return nil, err
				}
				switch data.Action {
				case 8:
					meldCount[seat]++
					action = mjaiEvent{"type": "ankan", "actor": seat, "consumed": append(consumed, tile)}
					kanActor, kanTile = seat, tile
				case 9:
					kind := strings.TrimSuffix(tile, "r")
					pon, ok := pons[seat][kind]
					if !ok {
						return nil, fmt.Errorf("added kan has no preceding pon")
					}
					delete(pons[seat], kind)
					action = mjaiEvent{"type": "kakan", "actor": seat, "pai": tile, "consumed": pon}
					kanActor, kanTile = seat, tile
				default:
					if lastDiscard < 0 || lastDiscard == seat || lastTile != tile {
						return nil, fmt.Errorf("call does not match last discard")
					}
					meldCount[seat]++
					kind := "chi"
					if data.Action == 5 {
						kind = "pon"
						pons[seat][strings.TrimSuffix(tile, "r")] = append([]string{tile}, consumed...)
					}
					if data.Action == 6 {
						kind = "daiminkan"
					}
					action = mjaiEvent{"type": kind, "actor": seat, "target": lastDiscard, "pai": tile, "consumed": consumed}
				}
				drawn[seat] = ""
			case 13:
				if n != 3 || tile != "N" {
					return nil, fmt.Errorf("invalid north extraction")
				}
				action = mjaiEvent{"type": "kita", "actor": seat, "pai": tile}
				drawn[seat] = ""
			case 7, 10:
				target := lastDiscard
				if data.Action == 10 {
					target = seat
				} else if kanActor >= 0 {
					target = kanActor
					if tile != kanTile {
						return nil, fmt.Errorf("ron does not match kan tile")
					}
				} else if tile != lastTile {
					return nil, fmt.Errorf("ron does not match discard")
				}
				if target < 0 {
					return nil, fmt.Errorf("missing win target")
				}
				wins = append(wins, win{seat, target, tile})
			default:
				return nil, fmt.Errorf("unsupported player action %d", data.Action)
			}
			if action != nil {
				out.Encode(action)
			}
		case 7:
			cards, err := cityTiles(data.Indicators)
			if err != nil {
				return nil, err
			}
			if len(cards) < len(indicators) {
				return nil, fmt.Errorf("invalid dora sequence")
			}
			for i, prior := range indicators {
				if cards[i] != prior {
					return nil, fmt.Errorf("invalid dora sequence")
				}
			}
			for _, tile := range cards[len(indicators):] {
				out.Encode(mjaiEvent{"type": "dora", "dora_marker": tile})
			}
			indicators = cards
		case 5:
			if data.End == nil || len(data.Profit) != n {
				return nil, fmt.Errorf("missing round results")
			}
			final, deltas := make([]int, n), make([]int, n)
			clear(seen)
			for _, result := range data.Profit {
				seat, ok := seats[result.ID]
				if !ok || seen[seat] || result.Points == nil {
					return nil, fmt.Errorf("invalid round scores")
				}
				seen[seat] = true
				final[seat] = *result.Points
				deltas[seat] = final[seat] - scores[seat]
			}
			switch *data.End {
			case 0, 1:
				if len(wins) == 0 || len(wins) != len(data.Wins) {
					return nil, fmt.Errorf("missing win actions")
				}
				details := make(map[int]cityWinDetail, len(data.Wins))
				for _, detail := range data.Wins {
					if seat, ok := seats[detail.ID]; ok {
						details[seat] = detail
					}
				}
				// The replay supplies aggregate deltas. Allocate the secondary wins
				// first, then keep honba and deposits in the remaining first result.
				changes := splitRonDeltas(deltas, len(wins), func(i int) (int, int, int) {
					w := wins[i]
					return w.actor, w.target, details[w.actor].Points
				})
				for i, result := range wins {
					if (*data.End == 1) != (result.actor == result.target) {
						return nil, fmt.Errorf("win type mismatch")
					}
					detail, found := details[result.actor]
					if !found {
						return nil, fmt.Errorf("missing win details")
					}
					ura, err := cityTiles(detail.Ura)
					if err != nil {
						return nil, err
					}
					payments := slices.Clone(changes[i])
					if result.actor == result.target {
						for seat := range payments {
							if seat != result.actor {
								payments[seat] += start.Honba * 100
							}
						}
					}
					score := editorWinScore(mjaiLine{Actor: result.actor, Target: result.target, Fu: detail.Fu, Fan: detail.Fan, Points: detail.Points, Deltas: payments}, oya, n)
					editorDetail := []any{result.actor, result.target, result.actor, score}
					for _, yaku := range detail.Yakus {
						if yaku.ID >= 0 && yaku.ID < len(cityYakuNames) && yaku.Fan > 0 {
							editorDetail = append(editorDetail, fmt.Sprintf("%s(%d飜)", cityYakuNames[yaku.ID], yaku.Fan))
						}
					}
					out.Encode(mjaiEvent{"type": "hora", "actor": result.actor, "target": result.target, "pai": result.tile, "deltas": changes[i], "ura_markers": ura, "tenhou_detail": editorDetail})
				}
			case 6:
				out.Encode(mjaiEvent{"type": "ryukyoku", "reason": "kyushukyuhai", "deltas": deltas})
			case 7:
				tenpais := make([]bool, n)
				for _, detail := range data.Wins {
					seat, ok := seats[detail.ID]
					if !ok {
						return nil, fmt.Errorf("unknown tenpai player")
					}
					tenpais[seat] = true
				}
				out.Encode(mjaiEvent{"type": "ryukyoku", "reason": "exhaustive_draw", "tenpais": tenpais, "deltas": deltas})
			default:
				return nil, fmt.Errorf("unsupported round result %d", *data.End)
			}
			out.Encode(mjaiEvent{"type": "end_kyoku"})
			return final, nil
		}
	}
	return nil, fmt.Errorf("missing round end")
}
