package hunter

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/buffs"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
)

// The hunter changes spelldata/patches.go makes to the game files' numbers.
func TestForeverHunterPatches(t *testing.T) {
	if arcaneShotBaseDamage != 235 {
		t.Errorf("Arcane Shot deals %v base damage, want 235", arcaneShotBaseDamage)
	}
	if got := buffs.HuntersMarkValue(0); math.Abs(got-90) > 1e-9 {
		t.Errorf("Hunter's Mark gives %v ranged attack power, want 90", got)
	}
	if got := buffs.TrueshotAuraValue(0); math.Abs(got-90) > 1e-9 {
		t.Errorf("Trueshot Aura gives %v ranged attack power, want 90", got)
	}

	player := &proto.Player{
		Name:               "Patched",
		Race:               proto.Race_RaceOrc,
		Class:              proto.Class_ClassHunter,
		Equipment:          &proto.EquipmentSpec{},
		TalentsString:      DefaultSVTalents,
		Spec:               DefaultOptions,
		Rotation:           &proto.APLRotation{},
		DistanceFromTarget: core.MaxMeleeRange,
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	hunter := sim.Raid.Parties[0].Players[0].(*Hunter)

	spell := func(id int32, name string) *core.Spell {
		s := hunter.GetSpell(core.ActionID{SpellID: id})
		if s == nil {
			t.Fatalf("the SV hunter has no %s", name)
		}
		return s
	}
	volley := spell(volleyRank.ID, "Volley")
	kick := spell(striderKickRank.ID, "Strider Kick")
	multi := spell(multiShotRank.ID, "Multi-Shot")
	aimed := spell(aimedShotRank.ID, "Aimed Shot")

	if volley.CD.Timer == nil || volley.CD.Duration != 30*time.Second {
		t.Errorf("Volley's cooldown is %v, want 30s", volley.CD.Duration)
	}
	if kick.CD.Duration != 8*time.Second {
		t.Errorf("Strider Kick's own cooldown is %v, want 8s", kick.CD.Duration)
	}
	if multi.CD.Timer == nil || multi.CD.Timer != aimed.CD.Timer {
		t.Fatal("Multi-Shot and Aimed Shot do not share a cooldown timer")
	}
	if kick.SharedCD.Timer != multi.CD.Timer || kick.SharedCD.Duration != multi.CD.Duration {
		t.Errorf("Strider Kick does not share Multi-Shot's cooldown (timer shared: %v, %v vs %v)",
			kick.SharedCD.Timer == multi.CD.Timer, kick.SharedCD.Duration, multi.CD.Duration)
	}
}
