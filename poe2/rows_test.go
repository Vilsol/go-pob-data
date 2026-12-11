package poe2

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Vilsol/go-pob-data/loader"
	"github.com/Vilsol/go-pob-data/testdata"
)

const version = "0.5"

type nopCache struct{}

func (nopCache) Get(string) ([]byte, error) { return nil, nil }
func (nopCache) Set(string, []byte) error   { return nil }
func (nopCache) Exists(string) bool         { return false }

// checkRows decodes every row of table as T and as a map, and requires each column T declares to be
// present in the row with the same value, so a misspelt tag or a wrong type cannot decode as zero.
func checkRows[T any](t *testing.T, version string, table string) {
	t.Helper()
	ctx := context.Background()

	rows, err := loader.LoadJSONTable[T](ctx, version, table, nopCache{})
	if err != nil {
		t.Fatal(err)
	}
	generic, err := loader.LoadJSONTable[map[string]any](ctx, version, table, nopCache{})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) == 0 || len(rows) != len(generic) {
		t.Fatalf("%s: %d typed rows, %d rows", table, len(rows), len(generic))
	}

	for i, row := range rows {
		b, err := json.Marshal(row)
		if err != nil {
			t.Fatal(err)
		}
		var declared map[string]any
		if err := json.Unmarshal(b, &declared); err != nil {
			t.Fatal(err)
		}
		if declared["_key"] != float64(i) {
			t.Fatalf("%s row %d has key %v", table, i, declared["_key"])
		}
		for column, value := range declared {
			got, ok := generic[i][column]
			if !ok {
				got, ok = generic[i][earlierColumns[table][column]]
			}
			if _, dropped := droppedColumns[table][column]; !ok && dropped {
				ok = isZero(value)
			}
			if !ok {
				t.Fatalf("%s %s has no column %s", version, table, column)
			}
			if !reflect.DeepEqual(value, got) && !(isEmptyList(value) && isEmptyList(got)) {
				t.Fatalf("%s row %d column %s: decoded %v, published %v", table, i, column, value, got)
			}
		}
	}
	t.Logf("%s: %d rows", table, len(rows))
}

func isZero(v any) bool {
	return v == nil || v == false || v == float64(0) || v == ""
}

func isEmptyList(v any) bool {
	l, ok := v.([]any)
	return v == nil || (ok && len(l) == 0)
}

func checkAll(t *testing.T, v string) {
	t.Helper()
	checkRows[GameConstant](t, v, GameConstantsTable)
	checkRows[PlayerMinionIntrinsicStat](t, v, PlayerMinionIntrinsicStatsTable)
	checkRows[SoulCore](t, v, SoulCoresTable)
	checkRows[SoulCoreStat](t, v, SoulCoreStatsTable)
	checkRows[SoulCoreType](t, v, SoulCoreTypesTable)
	checkRows[SoulCoreLimit](t, v, SoulCoreLimitsTable)
	checkRows[SoulCoreStatCategory](t, v, SoulCoreStatCategoriesTable)
	checkRows[QuestStaticReward](t, v, QuestStaticRewardsTable)
	checkRows[AlternatePassiveSkill](t, v, AlternatePassiveSkillsTable)
	checkRows[AlternatePassiveAddition](t, v, AlternatePassiveAdditionsTable)
	checkRows[Stat](t, v, StatsTable)
	checkRows[BaseItemType](t, v, BaseItemTypesTable)
	checkRows[ActiveSkillType](t, v, ActiveSkillTypeTable)
	checkRows[ActiveSkill](t, v, ActiveSkillsTable)
	checkRows[ActiveSkillWeaponRequirement](t, v, ActiveSkillWeaponRequirementTable)
	checkRows[WieldableClass](t, v, WieldableClassesTable)
	checkRows[ItemClass](t, v, ItemClassesTable)
	checkRows[ItemClassCategory](t, v, ItemClassCategoriesTable)
	checkRows[GrantedEffect](t, v, GrantedEffectsTable)
	checkRows[GrantedEffectPerLevel](t, v, GrantedEffectsPerLevelTable)
	checkRows[GrantedEffectStatSet](t, v, GrantedEffectStatSetsTable)
	checkRows[GrantedEffectStatSetPerLevel](t, v, GrantedEffectStatSetsPerLevelTable)
	checkRows[GrantedEffectQualityStat](t, v, GrantedEffectQualityStatsTable)
	checkRows[GrantedEffectLabel](t, v, GrantedEffectLabelsTable)
	checkRows[GemEffect](t, v, GemEffectsTable)
	checkRows[GemTag](t, v, GemTagsTable)
	checkRows[SkillGem](t, v, SkillGemsTable)
	checkRows[SupportGem](t, v, SupportGemsTable)
	checkRows[SupportGemFamily](t, v, SupportGemFamilyTable)
	checkRows[ItemExperiencePerLevel](t, v, ItemExperiencePerLevelTable)
	checkRows[CostType](t, v, CostTypesTable)
	checkRows[EffectivenessCostConstant](t, v, EffectivenessCostConstantsTable)
	checkRows[FlavourText](t, v, FlavourTextTable)
	checkRows[ClientString](t, v, ClientStringsTable)
	checkRows[ArmourType](t, v, ArmourTypesTable)
	checkRows[ShieldType](t, v, ShieldTypesTable)
	checkRows[WeaponType](t, v, WeaponTypesTable)
	checkRows[Flask](t, v, FlasksTable)
	checkRows[ComponentCharge](t, v, ComponentChargesTable)
	checkRows[UtilityFlaskBuff](t, v, UtilityFlaskBuffsTable)
	checkRows[BuffDefinition](t, v, BuffDefinitionsTable)
	checkRows[AttributeRequirement](t, v, AttributeRequirementsTable)
	checkRows[ItemSpirit](t, v, ItemSpiritTable)
	checkRows[ItemInherentSkill](t, v, ItemInherentSkillsTable)
	checkRows[ItemExperienceType](t, v, ItemExperienceTypesTable)
	checkRows[Tag](t, v, TagsTable)
	checkRows[SkillGemSupport](t, v, SkillGemSupportsTable)
	checkRows[CharacterMeleeSkill](t, v, CharacterMeleeSkillsTable)
	checkRows[MonsterVariety](t, v, MonsterVarietiesTable)
	checkRows[MonsterType](t, v, MonsterTypesTable)
	checkRows[MonsterResistance](t, v, MonsterResistancesTable)
	checkRows[MonsterCategory](t, v, MonsterCategoriesTable)
	checkRows[MonsterPack](t, v, MonsterPacksTable)
	checkRows[MonsterPackEntry](t, v, MonsterPackEntriesTable)
	checkRows[WorldArea](t, v, WorldAreasTable)
	checkRows[EndgameMap](t, v, EndgameMapsTable)
	checkRows[Mod](t, v, ModsTable)
}

func TestRows(t *testing.T) {
	testdata.ServeCommittedData(t)
	for _, v := range []string{version, "1.0"} {
		t.Run(v, func(t *testing.T) { checkAll(t, v) })
	}
}

func TestRowsLive(t *testing.T) {
	if testing.Short() {
		t.Skip("reads data.pob.gg")
	}
	checkAll(t, version)
}
