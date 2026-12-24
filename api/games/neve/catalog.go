package neve

import "encoding/json"

// The game's names, texts and numbers, as the site ships them: the engine's tables written
// to web/src/lib/games/neve/catalogo.json, so a match only sends ids. catalog_test.go keeps
// the file in step.

type catalog struct {
	Heroes   []*HeroDef           `json:"heroes"`
	Classes  []*ClassDef          `json:"classes"`
	Peoples  []*PeopleDef         `json:"peoples"`
	Scenes   []Scene              `json:"scenes"`
	Attrs    [6]string            `json:"attrs"`
	Items    map[string]itemEntry `json:"items"`
	Foes     map[string]foeEntry  `json:"foes"`
	Statuses map[string]textEntry `json:"statuses"`
	Levels   map[string]levelInfo `json:"levels"`
	Regions  []string             `json:"regions"`
	Towns    []string             `json:"towns"`
	Marks    []string             `json:"marks"`
	Sites    []string             `json:"sites"`
	Events   []string             `json:"events"`
}

type textEntry struct {
	Name string `json:"name"`
	Text string `json:"text"`
	Bad  bool   `json:"bad"`
}

type levelInfo struct {
	Days    int `json:"days"` // about how many the ice takes
	Candles int `json:"candles"`
}

type abilityEntry struct {
	Name  string `json:"name"`
	Power int    `json:"power,omitempty"`
	Heal  int    `json:"heal,omitempty"`
	Slots int    `json:"slots"`
	Mod   int    `json:"mod,omitempty"`
	All   bool   `json:"all,omitempty"`
	Magic bool   `json:"magic,omitempty"`
	Text  string `json:"text,omitempty"`
	Bolt  bool   `json:"bolt,omitempty"` // it shoots what was loaded
}

type itemEntry struct {
	Name      string         `json:"name"`
	Kind      string         `json:"kind"`
	Rarity    string         `json:"rarity"`
	Price     int            `json:"price"`
	Text      string         `json:"text,omitempty"`
	Type      string         `json:"type,omitempty"`
	Hands     int            `json:"hands,omitempty"`
	Weight    string         `json:"weight,omitempty"`
	Look      int            `json:"look,omitempty"` // which of each hero's five looks an outfit is
	Dur       int            `json:"dur,omitempty"`  // how much it takes before it breaks
	Uses      *Attr          `json:"uses,omitempty"`
	Far       bool           `json:"far,omitempty"`
	Abilities []abilityEntry `json:"abilities,omitempty"`
	Attr      *[6]int        `json:"attr,omitempty"`
	Armor     int            `json:"armor,omitempty"`
	Resist    int            `json:"resist,omitempty"`
	Life      int            `json:"life,omitempty"`
	Hearth    int            `json:"hearth,omitempty"`
	Aim       string         `json:"aim,omitempty"`   // who a consumable is for
	Where     string         `json:"where,omitempty"` // combate or estrada, when it isn't both
	Heals     bool           `json:"heals,omitempty"` // giving life is all it does
}

type foeEntry struct {
	Name   string `json:"name"`
	Region int    `json:"region"`
	Great  bool   `json:"great,omitempty"` // guardians, omens and the Invernia
	Back   bool   `json:"back,omitempty"`  // it fights from the back row
}

func catalogJSON() ([]byte, error) {
	c := catalog{
		Heroes: heroList, Classes: classList, Peoples: peopleList, Scenes: scenes, Attrs: attrNames, Items: map[string]itemEntry{}, Foes: map[string]foeEntry{}, Statuses: map[string]textEntry{},
		Levels: map[string]levelInfo{}, Regions: regionNames[:], Towns: townIDs[:], Sites: siteIDs[:],
	}
	for id, it := range items {
		e := itemEntry{Name: it.Name, Kind: it.Kind, Rarity: it.Rarity, Price: it.Price, Text: it.Text, Armor: it.Armor, Resist: it.Resist, Life: it.Life, Hearth: it.Hearth, Type: it.Type, Hands: it.Hands, Weight: it.Weight, Look: it.Look, Dur: it.Dur}
		switch it.Kind {
		case ItemWeapon:
			uses := it.Uses
			e.Uses, e.Far = &uses, it.Far
			for i := range it.Abilities {
				a := &it.Abilities[i]
				e.Abilities = append(e.Abilities, abilityEntry{a.Name, a.Power, a.Heal, a.Slots, a.Mod, a.All, a.Magic, a.text(), a.Bolt})
			}
		case ItemUse:
			e.Aim, e.Heals = aimOf(id), justHeals(id)
			if needsFight(id) {
				e.Where = "combate"
			} else if needsRoad(id) {
				e.Where = "estrada"
			}
		}
		if it.Attr != [6]int{} {
			attr := it.Attr
			e.Attr = &attr
		}
		c.Items[id] = e
	}
	for id, f := range foes {
		c.Foes[id] = foeEntry{f.Name, f.Region, f.Elite || f.Guardian > 0, f.Back}
	}
	for id, name := range statusNames {
		c.Statuses[id] = textEntry{name, statusTexts[id], bad(id)}
	}
	for id, l := range levels {
		c.Levels[id] = levelInfo{(Rows*10 + l.Pace - 1) / l.Pace, l.Candles}
	}
	for r := range regions {
		c.Marks = append(c.Marks, regionMarks[r]...)
		c.Events = append(c.Events, regionEvents[r]...)
	}
	c.Events = append(c.Events, "fogueira_da_promessa", "ultima_fogueira")
	b, err := json.MarshalIndent(c, "", "\t")
	return append(b, '\n'), err
}
