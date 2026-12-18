package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

type soulSeat struct {
	Seat      int    `json:"seat"`
	Name      string `json:"nickname"`
	Placement int    `json:"total_point"`
	Points    int    `json:"part_point_1"`
}
type soulData struct {
	Chang       int             `json:"chang"`
	Ju          int             `json:"ju"`
	Ben         int             `json:"ben"`
	Deposits    int             `json:"liqibang"`
	Scores      json.RawMessage `json:"scores"`
	Hand0       []string        `json:"tiles0"`
	Hand1       []string        `json:"tiles1"`
	Hand2       []string        `json:"tiles2"`
	Hand3       []string        `json:"tiles3"`
	Dora        string          `json:"dora"`
	Doras       []string        `json:"doras"`
	Seat        int             `json:"seat"`
	Tile        string          `json:"tile"`
	Tiles       json.RawMessage `json:"tiles"`
	From        []int           `json:"froms"`
	Type        int             `json:"type"`
	Tsumogiri   bool            `json:"moqie"`
	Reach       bool            `json:"is_liqi"`
	DoubleReach bool            `json:"is_wliqi"`
	Liqi        *struct {
		Seat   int  `json:"seat"`
		Failed bool `json:"failed"`
	} `json:"liqi"`
	Deltas []int `json:"delta_scores"`
	Hules  []struct {
		Seat    int      `json:"seat"`
		Tsumo   bool     `json:"zimo"`
		Tile    string   `json:"hu_tile"`
		Ura     []string `json:"li_doras"`
		Points  int      `json:"point_rong"`
		Small   int      `json:"point_zimo_xian"`
		Big     int      `json:"point_zimo_qin"`
		Fan     int      `json:"count"`
		Fu      int      `json:"fu"`
		Yakuman bool     `json:"yiman"`
		Yakus   []struct {
			ID  int `json:"id"`
			Han int `json:"val"`
		} `json:"fans"`
	} `json:"hules"`
	Nagashi bool `json:"liujumanguan"`
	Players []struct {
		Tenpai bool `json:"tingpai"`
	} `json:"players"`
}

var soulYakuNames = strings.Split("門前清自摸和 立直 槍槓 嶺上開花 海底摸月 河底撈魚 役牌白 役牌發 役牌中 自風牌 場風牌 断么九 一盃口 平和 混全帯么九 一気通貫 三色同順 両立直 三色同刻 三槓子 対々和 三暗刻 小三元 混老頭 七対子 純全帯么九 混一色 二盃口 清一色 一発 ドラ 赤ドラ 裏ドラ 抜きドラ 天和 地和 大三元 四暗刻 字一色 緑一色 清老頭 国士無双 小四喜 四槓子 九蓮宝燈 八連荘 純正九蓮宝燈 四暗刻単騎 国士無双１３面 大四喜", " ")

func soulTile(tile string) string {
	if len(tile) != 2 {
		return tile
	}
	if tile[1] == 'z' && tile[0] >= '1' && tile[0] <= '7' {
		return string("ESWNPFC"[tile[0]-'1'])
	}
	if tile[0] == '0' {
		return "5" + tile[1:] + "r"
	}
	return tile
}
func soulTiles(tiles []string) []string {
	for i, tile := range tiles {
		tiles[i] = soulTile(tile)
	}
	return tiles
}

func soulMJAI(record replay) ([]byte, error) {
	var meta struct {
		Accounts []soulSeat `json:"accounts"`
		Config   struct {
			Mode struct {
				Mode int `json:"mode"`
			} `json:"mode"`
		} `json:"config"`
		Result struct {
			Players []soulSeat `json:"players"`
		} `json:"result"`
	}
	if err := json.Unmarshal(record.Head, &meta); err != nil {
		return nil, err
	}
	n := len(meta.Result.Players)
	if n != 3 && n != 4 {
		return nil, fmt.Errorf("invalid Mahjong Soul final seat count")
	}
	names := make([]string, n)
	scores := make([]int, n)
	placement := make([]float64, n)
	for _, p := range meta.Accounts {
		if p.Seat < 0 || p.Seat >= n {
			return nil, fmt.Errorf("invalid seat")
		}
		names[p.Seat] = p.Name
	}
	for _, p := range meta.Result.Players {
		if p.Seat < 0 || p.Seat >= n {
			return nil, fmt.Errorf("invalid seat")
		}
		scores[p.Seat] = p.Points
		placement[p.Seat] = float64(p.Placement) / 1000
	}
	var buf bytes.Buffer
	out := json.NewEncoder(&buf)
	start := mjaiEvent{"type": "start_game", "names": names}
	// Mahjong Soul uses 1/2 for four-player and 11/12 for three-player games.
	switch meta.Config.Mode.Mode {
	case 1, 11:
		start["game_length"] = 1
	case 2, 12:
		start["game_length"] = 2
	}
	out.Encode(start)
	active := false
	oya, lastActor, indicators, pendingReach := -1, -1, 0, -1
	var accepted [4]bool
	accept := func(seat int) {
		if seat >= 0 && seat < n && !accepted[seat] {
			out.Encode(mjaiEvent{"type": "reach_accepted", "actor": seat})
			accepted[seat] = true
		}
	}
	reveal := func(tiles []string) {
		for ; indicators < len(tiles); indicators++ {
			out.Encode(mjaiEvent{"type": "dora", "dora_marker": soulTile(tiles[indicators])})
		}
	}
	for _, event := range record.Records {
		var d soulData
		if err := json.Unmarshal(event.Data, &d); err != nil {
			return nil, err
		}
		kind := strings.TrimPrefix(event.Name, ".lq.")
		if d.Seat < 0 || d.Seat >= n || (kind == "RecordNewRound") == active {
			return nil, fmt.Errorf("unexpected %s", kind)
		}
		if d.Liqi != nil && !d.Liqi.Failed {
			accept(d.Liqi.Seat)
		}
		switch kind {
		case "RecordNewRound":
			var points []int
			if json.Unmarshal(d.Scores, &points) != nil || len(points) != n || d.Ju < 0 || d.Ju >= n || d.Chang < 0 || d.Chang >= 4 {
				return nil, fmt.Errorf("invalid Mahjong Soul round")
			}
			hands := [][]string{d.Hand0, d.Hand1, d.Hand2, d.Hand3}[:n]
			oya = d.Ju
			for i, hand := range hands {
				want := 13
				if i == oya {
					want++
				}
				if len(hand) != want {
					return nil, fmt.Errorf("invalid Mahjong Soul deal")
				}
				soulTiles(hand)
			}
			draw := hands[oya][13]
			hands[oya] = hands[oya][:13]
			dora := d.Dora
			if len(d.Doras) > 0 {
				dora = d.Doras[0]
			}
			out.Encode(mjaiEvent{"type": "start_kyoku", "bakaze": string(mahjongWinds[d.Chang]), "kyoku": oya + 1, "honba": d.Ben, "kyotaku": d.Deposits, "oya": oya, "scores": points, "dora_marker": soulTile(dora), "tehais": hands})
			out.Encode(mjaiEvent{"type": "tsumo", "actor": oya, "pai": draw})
			active, indicators, lastActor, pendingReach, accepted = true, 1, -1, -1, [4]bool{}
		case "RecordDealTile":
			reveal(d.Doras)
			out.Encode(mjaiEvent{"type": "tsumo", "actor": d.Seat, "pai": soulTile(d.Tile)})
		case "RecordDiscardTile":
			if d.Reach || d.DoubleReach {
				out.Encode(mjaiEvent{"type": "reach", "actor": d.Seat})
				pendingReach = d.Seat
			}
			out.Encode(mjaiEvent{"type": "dahai", "actor": d.Seat, "pai": soulTile(d.Tile), "tsumogiri": d.Tsumogiri})
			lastActor = d.Seat
			reveal(d.Doras)
		case "RecordChiPengGang":
			var tiles []string
			kinds := []string{"chi", "pon", "daiminkan"}
			if d.Type < 0 || d.Type >= len(kinds) || json.Unmarshal(d.Tiles, &tiles) != nil || len(tiles) != len(d.From) {
				return nil, fmt.Errorf("invalid Mahjong Soul call")
			}
			var consumed []string
			target, tile := -1, ""
			for i, from := range d.From {
				if from == d.Seat {
					consumed = append(consumed, soulTile(tiles[i]))
				} else {
					target, tile = from, soulTile(tiles[i])
				}
			}
			if target < 0 || target >= n {
				return nil, fmt.Errorf("invalid Mahjong Soul call target")
			}
			out.Encode(mjaiEvent{"type": kinds[d.Type], "actor": d.Seat, "target": target, "pai": tile, "consumed": consumed})
			reveal(d.Doras)
		case "RecordAnGangAddGang":
			var tile string
			if json.Unmarshal(d.Tiles, &tile) != nil {
				return nil, fmt.Errorf("invalid Mahjong Soul kan")
			}
			tile = soulTile(tile)
			switch d.Type {
			case 2:
				out.Encode(mjaiEvent{"type": "kakan", "actor": d.Seat, "pai": tile})
				lastActor = d.Seat
			case 3:
				base := strings.TrimSuffix(tile, "r")
				tiles := []string{base, base, base, base}
				if len(base) == 2 && base[0] == '5' && !(n == 3 && base == "5m") {
					tiles[3] += "r"
				}
				out.Encode(mjaiEvent{"type": "ankan", "actor": d.Seat, "consumed": tiles})
				lastActor = d.Seat
			default:
				return nil, fmt.Errorf("invalid Mahjong Soul kan type")
			}
			reveal(d.Doras)
		case "RecordBaBei":
			out.Encode(mjaiEvent{"type": "kita", "actor": d.Seat, "pai": "N"})
			lastActor = d.Seat
			reveal(d.Doras)
		case "RecordHule":
			if len(d.Hules) == 0 || len(d.Deltas) != n {
				return nil, fmt.Errorf("invalid Mahjong Soul win result")
			}
			reveal(d.Doras)
			for _, h := range d.Hules {
				if h.Seat < 0 || h.Seat >= n || (len(d.Hules) > 1 && (h.Tsumo || lastActor < 0)) {
					return nil, fmt.Errorf("invalid Mahjong Soul win seat")
				}
			}
			changes := splitRonDeltas(d.Deltas, len(d.Hules), func(i int) (int, int, int) {
				h := d.Hules[i]
				return h.Seat, lastActor, h.Points
			})
			for i, h := range d.Hules {
				target := lastActor
				if h.Tsumo {
					target = h.Seat
				}
				if target < 0 || h.Seat < 0 || h.Seat >= n {
					return nil, fmt.Errorf("invalid Mahjong Soul win seat")
				}
				scoreText := editorScoreLabel(h.Fu, h.Fan, h.Yakuman)
				switch {
				case !h.Tsumo:
					scoreText += fmt.Sprintf("%d点", h.Points)
				case h.Seat == oya:
					scoreText += fmt.Sprintf("%d点∀", h.Big)
				default:
					scoreText += fmt.Sprintf("%d-%d点", h.Small, h.Big)
				}
				detail := []any{h.Seat, target, h.Seat, scoreText}
				for _, y := range h.Yakus {
					if y.ID > 0 && y.ID <= len(soulYakuNames) && y.Han > 0 {
						text := fmt.Sprintf("%s(%d飜)", soulYakuNames[y.ID-1], y.Han)
						if h.Yakuman {
							text = soulYakuNames[y.ID-1] + "(役満)"
						}
						detail = append(detail, text)
					}
				}
				out.Encode(mjaiEvent{"type": "hora", "actor": h.Seat, "target": target, "pai": soulTile(h.Tile), "deltas": changes[i], "ura_markers": soulTiles(h.Ura), "tenhou_detail": detail})
			}
			active = false
		case "RecordNoTile":
			accept(pendingReach)
			deltas := make([]int, n)
			var results []struct {
				Delta []int `json:"delta_scores"`
			}
			if len(d.Scores) != 0 && json.Unmarshal(d.Scores, &results) != nil {
				return nil, fmt.Errorf("invalid Mahjong Soul draw scores")
			}
			for _, r := range results {
				for i, v := range r.Delta {
					if i < n {
						deltas[i] += v
					}
				}
			}
			tenpais := make([]bool, n)
			for i, p := range d.Players {
				if i < n {
					tenpais[i] = p.Tenpai
				}
			}
			reason := "exhaustive_draw"
			if d.Nagashi {
				reason = "nagashimangan"
			}
			out.Encode(mjaiEvent{"type": "ryukyoku", "reason": reason, "deltas": deltas, "tenpais": tenpais})
			active = false
		case "RecordLiuJu":
			reasons := []string{"", "kyushukyuhai", "sufonrenta", "sukaikan", "suchareach", "sanchaho"}
			if d.Type <= 0 || d.Type >= len(reasons) {
				return nil, fmt.Errorf("unknown Mahjong Soul abortive draw")
			}
			if d.Type == 4 {
				accept(pendingReach)
			}
			out.Encode(mjaiEvent{"type": "ryukyoku", "reason": reasons[d.Type], "deltas": make([]int, n)})
			active = false
		default:
			return nil, fmt.Errorf("unsupported Mahjong Soul record %q", event.Name)
		}
		if !active {
			out.Encode(mjaiEvent{"type": "end_kyoku"})
		}
	}
	if active || len(record.Records) == 0 {
		return nil, fmt.Errorf("incomplete Mahjong Soul replay")
	}
	out.Encode(mjaiEvent{"type": "end_game", "scores": scores, "placement_points": placement})
	return buf.Bytes(), nil
}

func editorScoreLabel(fu, han int, yakuman bool) string {
	switch {
	case yakuman:
		return "役満"
	case han >= 13:
		return "数え役満"
	case han >= 11:
		return "三倍満"
	case han >= 8:
		return "倍満"
	case han >= 6:
		return "跳満"
	case han >= 5 || (han == 4 && fu >= 40) || (han == 3 && fu >= 70):
		return "満貫"
	case fu > 0 && han > 0:
		return fmt.Sprintf("%d符%d飜", fu, han)
	default:
		return ""
	}
}
