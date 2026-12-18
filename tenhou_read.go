package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type editorInput struct {
	Rating string              `json:"ratingc"`
	Names  []string            `json:"name"`
	Log    [][]json.RawMessage `json:"log"`
	Final  []float64           `json:"sc"`
}

type editorAction struct {
	tile int
	text string
}

func (a *editorAction) UnmarshalJSON(raw []byte) error {
	if len(raw) > 0 && raw[0] == '"' {
		return json.Unmarshal(raw, &a.text)
	}
	if len(raw) == 0 || raw[0] == 'n' {
		return fmt.Errorf("null editor action")
	}
	return json.Unmarshal(raw, &a.tile)
}

type editorTrack struct {
	takes, discards []editorAction
}
type editorOutcome struct {
	name    string
	results []mjaiEvent
	delta   []int
}

func editorScores(scores []int, n int) ([]int, error) {
	if len(scores) == n || (n == 3 && len(scores) == 4 && scores[3] == 0) {
		return scores[:n], nil
	}
	return nil, fmt.Errorf("expected %d seat scores", n)
}

func parseEditorOutcome(raw json.RawMessage, n int, ura []string) (editorOutcome, error) {
	result := editorOutcome{delta: make([]int, n)}
	var data []json.RawMessage
	if json.Unmarshal(raw, &data) != nil || len(data) == 0 || json.Unmarshal(data[0], &result.name) != nil {
		return result, fmt.Errorf("invalid editor round result")
	}
	if result.name == "和了" {
		if len(data) < 3 || len(data)%2 != 1 {
			return result, fmt.Errorf("invalid editor win result")
		}
		for i := 1; i < len(data); i += 2 {
			var delta []int
			var detail []any
			if json.Unmarshal(data[i], &delta) != nil || json.Unmarshal(data[i+1], &detail) != nil || len(detail) < 4 {
				return result, fmt.Errorf("invalid editor win details")
			}
			delta, err := editorScores(delta, n)
			if err != nil {
				return result, err
			}
			seat := func(i int) int {
				num, ok := detail[i].(float64)
				if !ok || num < 0 || num >= float64(n) || num != float64(int(num)) {
					return -1
				}
				return int(num)
			}
			actor, target := seat(0), seat(1)
			if actor < 0 || target < 0 {
				return result, fmt.Errorf("invalid editor winning seat")
			}
			if _, ok := detail[3].(string); !ok {
				return result, fmt.Errorf("invalid editor score text")
			}
			result.results = append(result.results, mjaiEvent{"type": "hora", "actor": actor, "target": target, "deltas": delta, "ura_markers": ura, "tenhou_detail": detail})
			for j, v := range delta {
				result.delta[j] += v
			}
		}
		return result, nil
	}
	if len(data) > 2 {
		return result, fmt.Errorf("invalid editor draw details")
	}
	if len(data) == 2 {
		var delta []int
		if err := json.Unmarshal(data[1], &delta); err != nil {
			return result, err
		}
		var err error
		result.delta, err = editorScores(delta, n)
		if err != nil {
			return result, err
		}
	}
	event := mjaiEvent{"type": "ryukyoku", "deltas": result.delta}
	reason := map[string]string{
		"九種九牌": "kyushukyuhai", "四風連打": "sufonrenta", "四家立直": "suchareach",
		"四槓散了": "sukaikan", "四開槓": "sukaikan", "三家和了": "sanchaho", "三家和": "sanchaho",
	}[result.name]
	switch {
	case reason != "":
		event["reason"] = reason
	case result.name == "流し満貫":
		event["reason"] = "nagashimangan"
	case result.name == "流局" || result.name == "荒牌平局" || result.name == "全員聴牌" || result.name == "全員不聴":
		// A zero-payment draw does not identify who was tenpai.
		tenpais := make([]bool, n)
		for i, v := range result.delta {
			tenpais[i] = v > 0 || result.name == "全員聴牌"
		}
		if slices.Contains(tenpais, true) || result.name == "全員不聴" {
			event["reason"], event["tenpais"] = "exhaustive_draw", tenpais
		}
	default:
		return result, fmt.Errorf("unsupported editor result %q", result.name)
	}
	result.results = []mjaiEvent{event}
	return result, nil
}

type editorPlayback struct {
	legacyCalls   bool
	tracks        []editorTrack
	take, discard [4]int
	dora          []string
	doraIndex     int
	outcome       editorOutcome
	events        []mjaiEvent
	lastTile      string
	lastActor     int
	pendingReach  int
	accepted      [4]bool
}

func (p *editorPlayback) emit(event mjaiEvent) { p.events = append(p.events, event) }

func (p *editorPlayback) acceptReach() {
	if p.pendingReach >= 0 {
		p.emit(mjaiEvent{"type": "reach_accepted", "actor": p.pendingReach})
		p.accepted[p.pendingReach] = true
		p.pendingReach = -1
	}
}

func (p *editorPlayback) finished() bool {
	for i, row := range p.tracks {
		if p.take[i] != len(row.takes) || p.discard[i] != len(row.discards) {
			return false
		}
	}
	return true
}

func (p *editorPlayback) play(actor int, budget *int) error {
	seats := len(p.tracks)
	reveal := func() {
		if p.doraIndex < len(p.dora) {
			p.emit(mjaiEvent{"type": "dora", "dora_marker": p.dora[p.doraIndex]})
			p.doraIndex++
		}
	}
	delayedDora := false
	for !p.finished() {
		row := p.tracks[actor]
		if p.take[actor] >= len(row.takes) {
			return fmt.Errorf("missing draw/call for seat %d", actor)
		}
		p.acceptReach()
		take := row.takes[p.take[actor]]
		p.take[actor]++
		drawn := ""
		if take.text == "" {
			tile, err := tileString(take.tile)
			if err != nil {
				return err
			}
			drawn = tile
			p.lastActor, p.lastTile = actor, tile
			p.emit(mjaiEvent{"type": "tsumo", "actor": actor, "pai": tile})
		} else {
			meld, err := parseEditorMeld(take.text)
			if err != nil {
				return err
			}
			target, ok := meld.target(actor, seats, p.legacyCalls)
			tiles, err := tileStrings(meld.tiles)
			if !ok || err != nil || target != p.lastActor || tiles[meld.index] != p.lastTile {
				return fmt.Errorf("call %q does not match last discard", take.text)
			}
			kind := map[byte]string{'c': "chi", 'p': "pon", 'm': "daiminkan"}[meld.mark]
			p.emit(mjaiEvent{"type": kind, "actor": actor, "target": target, "pai": p.lastTile, "consumed": slices.Delete(tiles, meld.index, meld.index+1)})
			if meld.mark == 'm' {
				if p.discard[actor] < len(row.discards) && row.discards[p.discard[actor]] == (editorAction{}) {
					p.discard[actor]++
				}
				delayedDora = true
				continue
			}
		}
		if p.discard[actor] >= len(row.discards) {
			if p.finished() {
				if delayedDora {
					reveal()
				}
				break
			}
			return fmt.Errorf("missing discard for seat %d", actor)
		}
		discard := row.discards[p.discard[actor]]
		p.discard[actor]++
		number := discard.tile
		if number == 0 && discard.text == "" && seats == 3 {
			p.emit(mjaiEvent{"type": "kita", "actor": actor, "pai": "N"})
			p.lastActor, p.lastTile = actor, "N"
			continue
		}
		reach := false
		if discard.text != "" {
			if strings.HasPrefix(discard.text, "r") {
				var err error
				number, err = strconv.Atoi(discard.text[1:])
				if err != nil {
					return err
				}
				reach = true
			} else {
				meld, err := parseEditorMeld(discard.text)
				if err != nil {
					return err
				}
				tiles, err := tileStrings(meld.tiles)
				if err != nil {
					return err
				}
				switch meld.mark {
				case 'a', 'k':
					if len(tiles) != 4 || (meld.mark == 'k' && meld.index > 2) {
						return fmt.Errorf("invalid kan %q", discard.text)
					}
					if delayedDora {
						reveal()
						delayedDora = false
					}
					if meld.mark == 'a' {
						p.emit(mjaiEvent{"type": "ankan", "actor": actor, "consumed": tiles})
						if !p.finished() {
							reveal()
						}
					} else {
						p.emit(mjaiEvent{"type": "kakan", "actor": actor, "pai": tiles[meld.index], "consumed": slices.Delete(slices.Clone(tiles), meld.index, meld.index+1)})
						delayedDora = true
					}
					p.lastActor, p.lastTile = actor, tiles[meld.index]
				case 'f':
					if seats != 3 || len(tiles) != 1 || tiles[0] != "N" {
						return fmt.Errorf("invalid north extraction")
					}
					p.emit(mjaiEvent{"type": "kita", "actor": actor, "pai": "N"})
					p.lastActor, p.lastTile = actor, "N"
				default:
					return fmt.Errorf("invalid editor discard %q", discard.text)
				}
				continue
			}
		}
		var tile string
		var err error
		if number == 60 {
			tile = drawn
			if tile == "" {
				return fmt.Errorf("tsumogiri without draw")
			}
		} else {
			tile, err = tileString(number)
			if err != nil {
				return err
			}
		}
		if delayedDora {
			reveal()
			delayedDora = false
		}
		if reach {
			p.emit(mjaiEvent{"type": "reach", "actor": actor})
			p.pendingReach = actor
		}
		p.emit(mjaiEvent{"type": "dahai", "actor": actor, "pai": tile, "tsumogiri": number == 60})
		p.lastActor, p.lastTile = actor, tile
		if p.finished() {
			break
		}
		next := (actor + 1) % seats
		var candidates []int
		for i, track := range p.tracks {
			if i == actor || p.take[i] >= len(track.takes) {
				continue
			}
			action := track.takes[p.take[i]]
			if action.text == "" {
				continue
			}
			meld, err := parseEditorMeld(action.text)
			if err != nil {
				return err
			}
			target, ok := meld.target(i, seats, p.legacyCalls)
			called, _ := tileString(meld.tiles[meld.index])
			if ok && target == actor && called == tile {
				candidates = append(candidates, i)
			}
		}
		if len(candidates) == 0 {
			actor = next
			continue
		}
		if len(candidates) == 1 && candidates[0] == next {
			actor = next
			continue
		}
		// A future call on an identical tile can also match. Try the possible
		// branches until the remaining draw/discard streams are all consumed.
		if p.take[next] < len(p.tracks[next].takes) && p.tracks[next].takes[p.take[next]].text == "" {
			candidates = append(candidates, next)
		}
		if len(candidates) == 1 {
			actor = candidates[0]
			continue
		}
		for _, candidate := range candidates {
			*budget = *budget - 1
			if *budget < 0 {
				return fmt.Errorf("ambiguous editor call sequence")
			}
			branch := *p
			branch.events = slices.Clone(p.events)
			if err := branch.play(candidate, budget); err == nil {
				*p = branch
				return nil
			}
		}
		return fmt.Errorf("could not reconstruct call order")
	}
	if p.doraIndex != len(p.dora) {
		return fmt.Errorf("unused dora indicators")
	}
	if p.outcome.name == "和了" {
		for _, e := range p.outcome.results {
			if e["target"].(int) != p.lastActor || p.lastTile == "" {
				return fmt.Errorf("win does not match final action")
			}
		}
	}
	return nil
}

func tenhouToMJAI(raw []byte) ([]byte, error) {
	var doc editorInput
	if json.Unmarshal(raw, &doc) != nil || len(doc.Log) == 0 {
		return nil, fmt.Errorf("invalid Tenhou editor JSON")
	}
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	var final []int
	// Older paifu exports used a three-slot round index and omitted ratingc.
	legacySanma := false
	if doc.Rating == "" {
		for _, row := range doc.Log {
			var seed []int
			if len(row) > 0 && json.Unmarshal(row[0], &seed) == nil && len(seed) == 3 && seed[0]%4 == 3 {
				legacySanma = true
				break
			}
		}
	}
	for i, row := range doc.Log {
		score, err := decodeEditorRound(row, doc.Names, i == 0, legacySanma, enc)
		if err != nil {
			return nil, fmt.Errorf("editor round %d: %w", i+1, err)
		}
		final = score
	}
	if len(doc.Final) >= 2*len(final) {
		for i := range final {
			v := doc.Final[2*i]
			if v != float64(int(v)) {
				return nil, fmt.Errorf("invalid editor final score")
			}
			final[i] = int(v)
		}
	}
	end := mjaiEvent{"type": "end_game", "scores": final}
	if len(doc.Final) >= 2*len(final) {
		placement := make([]float64, len(final))
		for i := range placement {
			placement[i] = doc.Final[2*i+1]
		}
		end["placement_points"] = placement
	}
	enc.Encode(end)
	return out.Bytes(), nil
}

func decodeEditorRound(row []json.RawMessage, names []string, first, legacySanma bool, out *json.Encoder) ([]int, error) {
	if len(row) != 17 && len(row) != 14 {
		return nil, fmt.Errorf("expected 17 (or 14 for three seats) round entries")
	}
	var seed, scores, dora, ura []int
	for i, dst := range []*[]int{&seed, &scores, &dora, &ura} {
		if err := json.Unmarshal(row[i], dst); err != nil {
			return nil, err
		}
	}
	n := (len(row) - 5) / 3
	if n == 4 {
		var fourth []int
		if json.Unmarshal(row[13], &fourth) != nil {
			return nil, fmt.Errorf("invalid fourth starting hand")
		}
		if len(fourth) == 0 {
			n = 3
		}
	}
	stride := 4
	if n == 3 && legacySanma {
		stride = 3
	}
	if len(seed) != 3 || seed[0] < 0 || seed[0] >= stride*4 || seed[0]%stride >= n || seed[1] < 0 || seed[2] < 0 || len(dora) == 0 || len(dora) > 5 {
		return nil, fmt.Errorf("invalid round header")
	}
	scores, err := editorScores(scores, n)
	if err != nil {
		return nil, err
	}
	doras, err := tileStrings(dora)
	if err != nil {
		return nil, err
	}
	uras, err := tileStrings(ura)
	if err != nil {
		return nil, err
	}
	outcome, err := parseEditorOutcome(row[len(row)-1], n, uras)
	if err != nil {
		return nil, err
	}
	p := editorPlayback{tracks: make([]editorTrack, n), dora: doras, doraIndex: 1, outcome: outcome, lastActor: -1, pendingReach: -1}
	hands := make([][]string, n)
	for i := 0; i < n; i++ {
		var hand []int
		rowStart := 4 + i*3
		if json.Unmarshal(row[rowStart], &hand) != nil || len(hand) != 13 {
			return nil, fmt.Errorf("invalid starting hand")
		}
		hands[i], err = tileStrings(hand)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(row[rowStart+1], &p.tracks[i].takes); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(row[rowStart+2], &p.tracks[i].discards); err != nil {
			return nil, err
		}
	}
	oya := seed[0] % stride
	p.legacyCalls = legacySanma
	budget := 256
	original := p
	if err := p.play(oya, &budget); err != nil {
		if n != 3 || legacySanma {
			return nil, err
		}
		// Older PF3 exports used the correct round numbering but wrapped calls
		// around three seats. Retry their direction encoding if needed.
		p = original
		p.legacyCalls = true
		budget = 256
		if retry := p.play(oya, &budget); retry != nil {
			return nil, err
		}
	}
	if outcome.name != "和了" && outcome.name != "三家和了" && outcome.name != "三家和" {
		p.acceptReach()
	}
	if first {
		playerNames := make([]string, n)
		copy(playerNames, names)
		out.Encode(mjaiEvent{"type": "start_game", "names": playerNames})
	}
	out.Encode(mjaiEvent{"type": "start_kyoku", "bakaze": string(mahjongWinds[seed[0]/stride]), "kyoku": oya + 1, "honba": seed[1], "kyotaku": seed[2], "oya": oya, "dora_marker": doras[0], "scores": scores, "tehais": hands})
	for _, e := range p.events {
		out.Encode(e)
	}
	rawDelta := 0
	nAccepted := 0
	for i, v := range outcome.delta {
		rawDelta += v
		if p.accepted[i] {
			nAccepted++
		}
	}
	depositsAlreadyIncluded := outcome.name != "和了" && nAccepted > 0 && rawDelta == -1000*nAccepted
	final := slices.Clone(scores)
	for i, delta := range outcome.delta {
		final[i] += delta
		if p.accepted[i] && !depositsAlreadyIncluded {
			final[i] -= 1000
		}
	}
	for _, e := range outcome.results {
		if e["type"] == "hora" {
			e["pai"] = p.lastTile
		}
		out.Encode(e)
	}
	out.Encode(mjaiEvent{"type": "end_kyoku"})
	return final, nil
}
