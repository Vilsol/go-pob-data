// Package poe2 holds rows of Path of Exile 2's tables, for loader.LoadRaw (the tuple assets of these
// rows, Tables) or loader.LoadJSONTable:
//
//	rows, err := loader.LoadRaw[*poe2.GameConstant](ctx, "0.5", poe2.GameConstantsTable, nil, cache)
//
// Only the columns consumers read are declared. A foreign key is the row index (Key) of the table it
// names, and a nullable one is a pointer.
package poe2

import (
	"encoding/json"

	"github.com/pkg/errors"
)

const (
	GameConstantsTable              = "GameConstants"
	PlayerMinionIntrinsicStatsTable = "PlayerMinionIntrinsicStats"
	SoulCoresTable                  = "SoulCores"
	SoulCoreStatsTable              = "SoulCoreStats"
	SoulCoreTypesTable              = "SoulCoreTypes"
	SoulCoreLimitsTable             = "SoulCoreLimits"
	SoulCoreStatCategoriesTable     = "SoulCoreStatCategories"
	QuestStaticRewardsTable         = "QuestStaticRewards"
	AlternatePassiveSkillsTable     = "AlternatePassiveSkills"
	AlternatePassiveAdditionsTable  = "AlternatePassiveAdditions"
	StatsTable                      = "Stats"
	BaseItemTypesTable              = "BaseItemTypes"
	CharacterMeleeSkillsTable       = "CharacterMeleeSkills"
)

type GameConstant struct {
	ID      string `json:"Id"`
	Key     int    `json:"_key"`
	Value   int    `json:"Value"`
	Divisor int    `json:"Divisor"`
}

type PlayerMinionIntrinsicStat struct {
	Key   int `json:"_key"`
	Stat  int `json:"Stat"`
	Value int `json:"Value"`
}

type SoulCore struct {
	Limit                          *int `json:"Limit"`
	TierHigher                     *int `json:"TierHigher"`
	Key                            int  `json:"_key"`
	BaseItemType                   int  `json:"BaseItemType"`
	RequiredLevel                  int  `json:"RequiredLevel"`
	Type                           int  `json:"Type"`
	IsSocketBound                  bool `json:"IsSocketBound"`
	CanSocketInMartialArtistSlots  bool `json:"CanSocketInMartialArtistSlots"`
	CanSocketInUniqueItems         bool `json:"CanSocketInUniqueItems"`
	CanSocketInJewellery           bool `json:"CanSocketInJewellery"`
	CanSocketInCorruptedSanctified bool `json:"CanSocketInCorruptedSanctified"`
}

type SoulCoreStat struct {
	Stats             []int `json:"Stats"`
	StatsValues       []int `json:"StatsValues"`
	BondedStats       []int `json:"BondedStats"`
	BondedStatsValues []int `json:"BondedStatsValues"`
	Key               int   `json:"_key"`
	SoulCore          int   `json:"SoulCore"`
	StatCategory      int   `json:"StatCategory"`
}

// SoulCoreType resolves SoulCore.Type.
type SoulCoreType struct {
	EffectStat   *int   `json:"EffectStat"`
	ID           string `json:"Id"`
	Name         string `json:"Name"`
	Key          int    `json:"_key"`
	SocketedStat int    `json:"SocketedStat"` // CountStat
}

// SoulCoreLimit resolves SoulCore.Limit.
type SoulCoreLimit struct {
	ID    string `json:"Id"`
	Text  string `json:"Text"` // Description
	Key   int    `json:"_key"`
	Limit int    `json:"Limit"`
}

// SoulCoreStatCategory resolves SoulCoreStat.StatCategory.
type SoulCoreStatCategory struct {
	ID                string `json:"Id"`
	Display           string `json:"Display"`           // Text
	TargetItemClasses []int  `json:"TargetItemClasses"` // ItemClass
	Key               int    `json:"_key"`
}

type QuestStaticReward struct {
	QuestKey          *int  `json:"QuestKey"`
	RewardStats       []int `json:"RewardStats"`
	RewardStatsValues []int `json:"RewardStatsValues"`
	Key               int   `json:"_key"`
	QuestFlag         int   `json:"QuestFlag"`
}

type AlternatePassiveSkill struct {
	ID                   string `json:"Id"`
	Name                 string `json:"Name"`
	FlavourText          string `json:"FlavourText"`
	DDSIcon              string `json:"DDSIcon"`
	PassiveType          []int  `json:"PassiveType"`
	Stats                []int  `json:"Stats"`
	Key                  int    `json:"_key"`
	AlternateTreeVersion int    `json:"AlternateTreeVersion"`
	Stat1Min             int    `json:"Stat1Min"`
	Stat1Max             int    `json:"Stat1Max"`
	Stat2Min             int    `json:"Stat2Min"`
	Stat2Max             int    `json:"Stat2Max"`
	Stat3Min             int    `json:"Stat3Min"`
	Stat3Max             int    `json:"Stat3Max"`
	Stat4Min             int    `json:"Stat4Min"`
	Stat4Max             int    `json:"Stat4Max"`
	Stat5Min             int    `json:"Stat5Min"`
	Stat5Max             int    `json:"Stat5Max"`
	Stat6Min             int    `json:"Stat6Min"`
	Stat6Max             int    `json:"Stat6Max"`
	SpawnWeight          int    `json:"SpawnWeight"`
	ConquerorIndex       int    `json:"ConquerorIndex"`
	RandomMin            int    `json:"RandomMin"`
	RandomMax            int    `json:"RandomMax"`
	ConquerorVersion     int    `json:"ConquerorVersion"`
	ConquerorSpawnWeight int    `json:"ConquerorSpawnWeight"`
}

type AlternatePassiveAddition struct {
	ID                   string `json:"Id"`
	Stats                []int  `json:"Stats"`
	PassiveType          []int  `json:"PassiveType"`
	Key                  int    `json:"_key"`
	AlternateTreeVersion int    `json:"AlternateTreeVersion"`
	SpawnWeight          int    `json:"SpawnWeight"`
	Stat1Min             int    `json:"Stat1Min"`
	Stat1Max             int    `json:"Stat1Max"`
	Stat2Min             int    `json:"Stat2Min"`
	Stat2Max             int    `json:"Stat2Max"`
	Stat3Min             int    `json:"Stat3Min"`
	Stat3Max             int    `json:"Stat3Max"`
}

// Stat resolves the stat keys of the other rows.
type Stat struct {
	ID                  string `json:"Id"`
	Key                 int    `json:"_key"`
	CannotGrantToMinion bool   `json:"CannotGrantToMinion"`
}

// BaseItemType resolves SoulCore.BaseItemType.
type BaseItemType struct {
	ID           string `json:"Id"`
	Name         string `json:"Name"`
	InheritsFrom string `json:"InheritsFrom"`  // BaseType
	ImplicitMods []int  `json:"Implicit_Mods"` // ImplicitMods
	Tags         []int  `json:"Tags"`
	Key          int    `json:"_key"`
	ItemClass    int    `json:"ItemClass"`
	DropLevel    int    `json:"DropLevel"`
}

// CharacterMeleeSkill is a default attack: the skill gems granted for a main-hand and off-hand
// WieldableClasses pair.
type CharacterMeleeSkill struct {
	SkillGems []int `json:"SkillGems"` // SkillGem
	Key       int   `json:"_key"`
	MainHand  int   `json:"MainHand"` // MainHandItem
	OffHand   int   `json:"OffHand"`  // OffHandItem
}

// earlierColumns are, by table and column, the column an earlier schema left the same data in; a row
// lacking the column decodes it from there.
var earlierColumns = map[string]map[string]string{
	StatsTable:                  {"CannotGrantToMinion": "Var13"},
	GrantedEffectStatSetsTable:  {"UseSetAttackMulti": "Var9"},
	GemEffectsTable:             {"GrantedEffectDisplayOrder": "Var12"},
	GrantedEffectsPerLevelTable: {"ReservationMultiplier": "EffectOnPlayer"},
	MonsterTypesTable:           {"BaseDamageIgnoresAttackSpeed": "Var8"},
	ItemInherentSkillsTable:     {"NoReservation": "IsWeapon"},
}

// droppedColumns are, by table, the columns a later schema no longer has, with why reading zero there is
// right.
var droppedColumns = map[string]map[string]string{
	FlasksTable: {"BuffDefinition": "1.0 has GrantedEffect, a GrantedEffectsPerLevel row, there; every 0.5 and 1.0 row is null"},
}

// unmarshalRenamed decodes a row of table into v, taking each column the row lacks from its earlier name.
func unmarshalRenamed(table string, b []byte, v any) error {
	var row map[string]json.RawMessage
	if err := json.Unmarshal(b, &row); err != nil {
		return errors.Wrapf(err, "failed to decode a %s row", table)
	}
	renamed := false
	for column, earlier := range earlierColumns[table] {
		if _, ok := row[column]; ok {
			continue
		}
		if value, ok := row[earlier]; ok {
			row[column] = value
			renamed = true
		}
	}
	if renamed {
		var err error
		if b, err = json.Marshal(row); err != nil {
			return errors.Wrapf(err, "failed to encode a %s row", table)
		}
	}
	return errors.Wrapf(json.Unmarshal(b, v), "failed to decode a %s row", table)
}

func (s *Stat) UnmarshalJSON(b []byte) error {
	type plain Stat
	return unmarshalRenamed(StatsTable, b, (*plain)(s))
}

func (s *GrantedEffectStatSet) UnmarshalJSON(b []byte) error {
	type plain GrantedEffectStatSet
	return unmarshalRenamed(GrantedEffectStatSetsTable, b, (*plain)(s))
}

func (g *GemEffect) UnmarshalJSON(b []byte) error {
	type plain GemEffect
	return unmarshalRenamed(GemEffectsTable, b, (*plain)(g))
}

func (g *GrantedEffectPerLevel) UnmarshalJSON(b []byte) error {
	type plain GrantedEffectPerLevel
	return unmarshalRenamed(GrantedEffectsPerLevelTable, b, (*plain)(g))
}

func (m *MonsterType) UnmarshalJSON(b []byte) error {
	type plain MonsterType
	return unmarshalRenamed(MonsterTypesTable, b, (*plain)(m))
}

func (i *ItemInherentSkill) UnmarshalJSON(b []byte) error {
	type plain ItemInherentSkill
	return unmarshalRenamed(ItemInherentSkillsTable, b, (*plain)(i))
}
