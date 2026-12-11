package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type tenhouRecord struct {
	Title []string   `json:"title"`
	Names []string   `json:"name"`
	Rule  tenhouRule `json:"rule"`
	Log   [][]any    `json:"log"`
	Final []float64  `json:"sc,omitempty"`
}
type tenhouRule struct {
	Display string `json:"disp"`
	Aka     int    `json:"aka"`
	Aka51   int    `json:"aka51"`
	Aka52   int    `json:"aka52"`
	Aka53   int    `json:"aka53"`
}

type mjaiLine struct {
	GameLength   int        `json:"game_length"`
	Type         string     `json:"type"`
	Names        []string   `json:"names"`
	Scores       []int      `json:"scores"`
	Bakaze       string     `json:"bakaze"`
	Kyoku        int        `json:"kyoku"`
	Honba        int        `json:"honba"`
	Kyotaku      int        `json:"kyotaku"`
	Oya          int        `json:"oya"`
	Dora         string     `json:"dora_marker"`
	Hands        [][]string `json:"tehais"`
	Actor        int        `json:"actor"`
	Target       int        `json:"target"`
	Pai          string     `json:"pai"`
	Consumed     []string   `json:"consumed"`
	Tsumogiri    bool       `json:"tsumogiri"`
	Deltas       []int      `json:"deltas"`
	Ura          []string   `json:"ura_markers"`
	Uradora      []string   `json:"uradora_markers"`
	Reason       string     `json:"reason"`
	Tenpais      []bool     `json:"tenpais"`
	Fan          int        `json:"fan"`
	Fu           int        `json:"fu"`
	Points       int        `json:"hora_points"`
	Yakus        [][]any    `json:"yakus"`
	Placement    []float64  `json:"placement_points"`
	TenhouDetail []any      `json:"tenhou_detail"`
}

const mahjongWinds = "ESWN"

func tileNumber(tile string) (int, error) {
	if len(tile) == 1 {
		if i := strings.IndexByte("ESWNPFC", tile[0]); i >= 0 {
			return 41 + i, nil
		}
	}
	if len(tile) == 2 || len(tile) == 3 {
		rank, suit := int(tile[0]-'0'), strings.IndexByte("mps", tile[1])
		if rank >= 1 && rank <= 9 && suit >= 0 {
			if len(tile) == 2 {
				return 10*(suit+1) + rank, nil
			}
			if rank == 5 && tile[2] == 'r' {
				return 51 + suit, nil
			}
		}
	}
	return 0, fmt.Errorf("invalid or hidden tile %q", tile)
}

func tileString(number int) (string, error) {
	switch {
	case number >= 41 && number <= 47:
		return string("ESWNPFC"[number-41]), nil
	case number >= 51 && number <= 53:
		return fmt.Sprintf("5%cr", "mps"[number-51]), nil
	case number >= 11 && number <= 39 && number%10 != 0:
		return fmt.Sprintf("%d%c", number%10, "mps"[number/10-1]), nil
	default:
		return "", fmt.Errorf("invalid editor tile %d", number)
	}
}

func tileNumbers(tiles []string) ([]int, error) {
	out := make([]int, len(tiles))
	for i, tile := range tiles {
		id, err := tileNumber(tile)
		if err != nil {
			return nil, err
		}
		out[i] = id
	}
	return out, nil
}

func tileStrings(tiles []int) ([]string, error) {
	out := make([]string, len(tiles))
	for i, tile := range tiles {
		face, err := tileString(tile)
		if err != nil {
			return nil, err
		}
		out[i] = face
	}
	return out, nil
}

type editorMeld struct {
	mark  byte
	index int
	tiles []int
}

func (m editorMeld) String() string {
	var text strings.Builder
	for i, tile := range m.tiles {
		if i == m.index {
			text.WriteByte(m.mark)
		}
		text.WriteString(strconv.Itoa(tile))
	}
	return text.String()
}

func parseEditorMeld(text string) (editorMeld, error) {
	var m editorMeld
	original := text
	for len(text) > 0 {
		if text[0] < '0' || text[0] > '9' {
			if m.mark != 0 {
				break
			}
			m.mark, m.index = text[0], len(m.tiles)
			text = text[1:]
		}
		if len(text) < 2 {
			break
		}
		tile, err := strconv.Atoi(text[:2])
		if err != nil {
			break
		}
		if _, err := tileString(tile); err != nil {
			break
		}
		m.tiles = append(m.tiles, tile)
		text = text[2:]
	}
	if text != "" || m.mark == 0 || m.index >= len(m.tiles) {
		return m, fmt.Errorf("invalid editor action %q", original)
	}
	return m, nil
}

func (m editorMeld) target(actor, seats int) (int, bool) {
	index := m.index
	switch m.mark {
	case 'c':
		if len(m.tiles) != 3 || index != 0 || seats != 4 {
			return 0, false
		}
	case 'p':
		if len(m.tiles) != 3 {
			return 0, false
		}
	case 'm':
		if len(m.tiles) != 4 || index == 2 {
			return 0, false
		}
		if index == 3 {
			index = 2
		}
	default:
		return 0, false
	}
	if index == 0 {
		return (actor + seats - 1) % seats, true
	}
	if seats == 3 {
		return (actor + 1) % seats, true
	}
	return (actor + 3 - index) % seats, true
}

func normalizedTile(tile int) int {
	if tile >= 51 && tile <= 53 {
		return 15 + 10*(tile-51)
	}
	return tile
}

var editorDrawNames = map[string]string{
	"fanpai": "流局", "exhaustive_draw": "流局", "nagashimangan": "流し満貫",
	"kyushukyuhai": "九種九牌", "kyushu_kyuhai": "九種九牌", "yao9": "九種九牌",
	"sufonrenta": "四風連打", "kaze4": "四風連打", "suchareach": "四家立直", "reach4": "四家立直",
	"sukaikan": "四槓散了", "kan4": "四槓散了", "sanchaho": "三家和了", "ron3": "三家和了",
}

type editorSeat struct {
	hand     []int
	takes    []any
	discards []any
	reach    bool
	drawn    int
	pons     map[int]editorMeld
}

type editorRound struct {
	seed, scores, dora, ura []int
	seats                   []editorSeat
	result                  []any
}

func (r *editorRound) encode() []any {
	row := []any{r.seed, r.scores, r.dora, r.ura}
	for i := 0; i < 4; i++ {
		if i >= len(r.seats) {
			row = append(row, []int{}, []any{}, []any{})
			continue
		}
		p := r.seats[i]
		row = append(row, p.hand, p.takes, p.discards)
	}
	return append(row, r.result)
}

func mjaiToTenhou(raw []byte) ([]byte, error) {
	doc := tenhouRecord{Title: []string{"", ""}}
	var round *editorRound
	var started, ended, south bool
	gameLength := 0
	var red [3]int
	scanner := bufio.NewScanner(bytes.NewReader(raw))
	scanner.Buffer(make([]byte, 4096), maxBytes)
	for line := 1; scanner.Scan(); line++ {
		if len(bytes.TrimSpace(scanner.Bytes())) == 0 {
			continue
		}
		var e mjaiLine
		if err := json.Unmarshal(scanner.Bytes(), &e); err != nil {
			return nil, fmt.Errorf("MJAI line %d: %w", line, err)
		}
		if ended {
			return nil, fmt.Errorf("event after end_game")
		}
		switch e.Type {
		case "start_game":
			if started || round != nil {
				return nil, fmt.Errorf("duplicate start_game")
			}
			started = true
			doc.Names = e.Names
			gameLength = e.GameLength
		case "start_kyoku":
			n := len(e.Hands)
			if !started || round != nil || (n != 3 && n != 4) || len(e.Scores) != n ||
				e.Kyoku < 1 || e.Kyoku > n || e.Oya != e.Kyoku-1 || len(e.Bakaze) != 1 || e.Honba < 0 || e.Kyotaku < 0 {
				return nil, fmt.Errorf("invalid MJAI round start")
			}
			wind := strings.Index(mahjongWinds, e.Bakaze)
			if wind < 0 {
				return nil, fmt.Errorf("unknown round wind")
			}
			if len(doc.Names) == 0 {
				doc.Names = make([]string, n)
			}
			if len(doc.Names) != n {
				return nil, fmt.Errorf("inconsistent player count")
			}
			south = south || wind > 0
			dora, err := tileNumber(e.Dora)
			if err != nil {
				return nil, err
			}
			// The editor uses four slots even when the fourth seat is empty.
			round = &editorRound{seed: []int{wind*n + e.Kyoku - 1, e.Honba, e.Kyotaku}, scores: append([]int{}, e.Scores...), dora: []int{dora}, ura: []int{}, seats: make([]editorSeat, n)}
			if n == 3 {
				round.scores = append(round.scores, 0)
			}
			for i, tiles := range e.Hands {
				if len(tiles) != 13 {
					return nil, fmt.Errorf("seat %d does not have 13 starting tiles", i)
				}
				hand, err := tileNumbers(tiles)
				if err != nil {
					return nil, err
				}
				round.seats[i] = editorSeat{hand: hand, takes: []any{}, discards: []any{}, pons: make(map[int]editorMeld)}
			}
		case "end_kyoku":
			if round == nil || len(round.result) == 0 {
				return nil, fmt.Errorf("round ends without a result")
			}
			// Count each visible physical red tile once: initial hands, draws and indicators.
			var counts [3]int
			add := func(t int) {
				if t >= 51 && t <= 53 {
					counts[t-51]++
				}
			}
			for _, p := range round.seats {
				for _, t := range p.hand {
					add(t)
				}
				for _, t := range p.takes {
					if id, ok := t.(int); ok {
						add(id)
					}
				}
			}
			for _, t := range round.dora {
				add(t)
			}
			for _, t := range round.ura {
				add(t)
			}
			for i, v := range counts {
				red[i] = max(red[i], v)
			}
			doc.Log = append(doc.Log, round.encode())
			round = nil
		case "end_game":
			if round != nil || len(doc.Log) == 0 {
				return nil, fmt.Errorf("incomplete MJAI game")
			}
			if len(e.Scores) == len(doc.Names) && len(e.Scores) != 0 {
				for seat, score := range e.Scores {
					var placement float64
					if len(e.Placement) == len(e.Scores) {
						placement = e.Placement[seat]
					}
					doc.Final = append(doc.Final, float64(score), placement)
				}
				if len(e.Scores) == 3 {
					doc.Final = append(doc.Final, 0, 0)
				}
			}
			ended = true
		case "none":
		default:
			if round == nil {
				return nil, fmt.Errorf("%s outside round", e.Type)
			}
			if err := round.add(e); err != nil {
				return nil, fmt.Errorf("MJAI line %d: %w", line, err)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if !ended {
		return nil, fmt.Errorf("missing end_game")
	}
	players := "四"
	if len(doc.Names) == 3 {
		players = "三"
		doc.Names = append(doc.Names, "")
	}
	length := "東"
	if gameLength == 2 || (gameLength == 0 && south) {
		// Some Tenhou JSON readers treat any occurrence of 東 as an east-only game.
		length = "南"
	}
	// Visible red tiles establish at least these counts. An unseen red tile cannot be inferred.
	doc.Rule = tenhouRule{Display: players + length, Aka: max(red[0], red[1], red[2]), Aka51: red[0], Aka52: red[1], Aka53: red[2]}
	encoded, err := json.Marshal(doc)
	return append(encoded, '\n'), err
}

func (r *editorRound) add(e mjaiLine) error {
	n := len(r.seats)
	if e.Actor < 0 || e.Actor >= n {
		return fmt.Errorf("invalid actor")
	}
	p := &r.seats[e.Actor]
	switch e.Type {
	case "tsumo", "dahai", "chi", "pon", "daiminkan", "kakan":
		tile, err := tileNumber(e.Pai)
		if err != nil {
			return err
		}
		switch e.Type {
		case "tsumo":
			p.drawn = tile
			p.takes = append(p.takes, tile)
		case "dahai":
			p.drawn = 0
			if e.Tsumogiri {
				tile = 60
			}
			if p.reach {
				p.discards = append(p.discards, fmt.Sprintf("r%d", tile))
				p.reach = false
			} else {
				p.discards = append(p.discards, tile)
			}
		case "kakan":
			pon, ok := p.pons[normalizedTile(tile)]
			if !ok {
				return fmt.Errorf("added kan has no matching pon")
			}
			tiles := slices.Insert(slices.Clone(pon.tiles), pon.index, tile)
			p.discards = append(p.discards, editorMeld{'k', pon.index, tiles}.String())
			delete(p.pons, normalizedTile(tile))
		default:
			if e.Target < 0 || e.Target >= n || e.Actor == e.Target {
				return fmt.Errorf("invalid call target")
			}
			tiles, err := tileNumbers(e.Consumed)
			if err != nil {
				return err
			}
			mark := map[string]byte{"chi": 'c', "pon": 'p', "daiminkan": 'm'}[e.Type]
			expected := 2
			if mark == 'm' {
				expected = 3
			}
			if len(tiles) != expected {
				return fmt.Errorf("invalid consumed tiles")
			}
			offset := (e.Target - e.Actor + n) % n
			index := 0
			if offset != n-1 {
				index = 3 - offset
				if n == 3 {
					index = 2
				}
				if mark == 'm' && index == 2 {
					index = 3
				}
			}
			if mark == 'c' && (offset != n-1 || n != 4) {
				return fmt.Errorf("invalid chi source")
			}
			m := editorMeld{mark, index, slices.Insert(tiles, index, tile)}
			p.takes = append(p.takes, m.String())
			if mark == 'p' {
				p.pons[normalizedTile(tile)] = m
			}
			if mark == 'm' {
				p.discards = append(p.discards, 0)
			}
		}
	case "ankan":
		tiles, err := tileNumbers(e.Consumed)
		if err != nil {
			return err
		}
		if len(tiles) != 4 {
			return fmt.Errorf("invalid closed kan")
		}
		p.discards = append(p.discards, editorMeld{'a', 3, tiles}.String())
	case "kita", "nukidora":
		if n != 3 || (e.Pai != "" && e.Pai != "N") {
			return fmt.Errorf("invalid north extraction")
		}
		if p.drawn == 44 {
			p.discards = append(p.discards, "f44")
		} else {
			p.discards = append(p.discards, 0)
		}
		p.drawn = 0
	case "reach":
		p.reach = true
	case "reach_accepted":
	case "dora":
		tile, err := tileNumber(e.Dora)
		if err != nil {
			return err
		}
		r.dora = append(r.dora, tile)
	case "hora":
		if e.Target < 0 || e.Target >= n || len(e.Deltas) != n {
			return fmt.Errorf("invalid hora result")
		}
		if len(r.result) == 0 {
			r.result = []any{"和了"}
		}
		if r.result[0] != "和了" {
			return fmt.Errorf("conflicting round results")
		}
		ura := e.Ura
		if len(ura) == 0 {
			ura = e.Uradora
		}
		if len(ura) > 0 && len(r.ura) == 0 {
			tiles, err := tileNumbers(ura)
			if err != nil {
				return err
			}
			r.ura = tiles
		}
		detail := e.TenhouDetail
		if len(detail) < 4 {
			detail = []any{e.Actor, e.Target, e.Actor, editorWinScore(e, r.seed[0]%n, n)}
			for _, pair := range e.Yakus {
				if len(pair) == 2 {
					if label, ok := pair[0].(string); ok {
						detail = append(detail, fmt.Sprintf("%s(%v飜)", editorYakuLabel(label), pair[1]))
					}
				}
			}
		}
		r.result = append(r.result, r.padScores(e.Deltas), detail)
	case "ryukyoku":
		name := editorDrawNames[strings.ToLower(e.Reason)]
		if e.Reason == "" {
			name = "流局"
		}
		if name == "" || len(r.result) != 0 || (len(e.Deltas) != 0 && len(e.Deltas) != n) {
			return fmt.Errorf("invalid draw result")
		}
		r.result = []any{name}
		if len(e.Deltas) > 0 {
			r.result = append(r.result, r.padScores(e.Deltas))
		}
	default:
		return fmt.Errorf("unsupported MJAI event %q", e.Type)
	}
	return nil
}
func (r *editorRound) padScores(scores []int) []int {
	if len(scores) == 3 {
		return append(slices.Clone(scores), 0)
	}
	return scores
}

func editorWinScore(e mjaiLine, dealer, n int) string {
	points := e.Points
	if points <= 0 {
		// Sum paid losses, excluding any pre-existing riichi deposit credited to the winner.
		for _, delta := range e.Deltas {
			if delta < 0 {
				points -= delta
			}
		}
	}
	prefix := editorScoreLabel(e.Fu, e.Fan, e.Fan >= 13 && e.Fu == 0)
	if e.Actor != e.Target {
		return fmt.Sprintf("%s%d点", prefix, points)
	}
	if e.Actor == dealer {
		return fmt.Sprintf("%s%d点∀", prefix, points/(n-1))
	}
	other, dealerPay := 0, 0
	for seat, delta := range e.Deltas {
		if seat == dealer {
			dealerPay = -delta
		} else if seat != e.Actor {
			other = -delta
		}
	}
	return fmt.Sprintf("%s%d-%d点", prefix, other, dealerPay)
}

// MJAI names are defined independently from the editor's display labels.
func editorYakuLabel(yaku string) string {
	names := strings.Fields("menzenchin_tsumoho reach chankan rinshankaiho haiteiraoyue hoteiraoyui sangenpai sangenpai sangenpai jikaze bakaze tanyaochu ipeko pinfu honchantaiyao ikkitsukan sanshokudojun double_reach sanshokudoko sankantsu toitoiho sananko shosangen honroto chitoitsu junchantaiyao honiso ryanpeko chiniso ippatsu dora akadora uradora nukidora tenho chiho daisangen suanko tsuiso ryuiso chinroto kokushimuso shosushi sukantsu churenpoton")
	if yaku == "sangenpai" {
		return "三元牌"
	}
	if i := slices.Index(names, yaku); i >= 0 {
		return soulYakuNames[i]
	}
	return yaku
}

func splitRonDeltas(total []int, wins int, winner func(int) (actor, target, points int)) [][]int {
	changes := make([][]int, wins)
	changes[0] = slices.Clone(total)
	for i := 1; i < wins; i++ {
		actor, target, points := winner(i)
		delta := make([]int, len(total))
		delta[actor], delta[target] = points, -points
		changes[0][actor] -= points
		changes[0][target] += points
		changes[i] = delta
	}
	return changes
}
