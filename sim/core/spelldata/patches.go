package spelldata

import "fmt"

// Changes to the game files' numbers that the game has not shipped (or that this fork wants to try),
// applied once by install, right after the store is filled and before any package reads a row. So
// everything that reads a patched row sees the new number: the class's own abilities and the raid
// buff or debuff versions the other specs' sims use.
//
// A patch names the number it expects to replace, and install panics when the row holds neither that
// nor the patched one, so a game files update that changes the same number is noticed instead of
// silently overwritten. A row already patched is left as it is: tests install the store again.
type patch struct {
	Reason string
	Apply  func() error
}

var patches = []patch{
	{"Arcane Shot (rank 8) deals 235 damage, not 280",
		setBase(14287, 0, 280, 235)},
	{"Hunter's Mark (rank 4) gives attackers 90 ranged attack power, not 143",
		setBase(14325, 1, 143, 90)},
	{"Trueshot Aura (rank 5) gives 90 ranged attack power, not 100",
		setBase(20906, 0, 100, 90)},
	{"Lone Wolf: 15% damage, not 20% (the aura)",
		setBase(415370, 0, 20, 15)},
	{"Lone Wolf: 15% damage, not 20% (the dummy the pet's divisor reads)",
		setBase(415370, 1, 20, 15)},
	{"Volley has a 30 s cooldown (every rank)",
		setCooldown(30000, 0, 1510, 14294, 14295)},
	{"Strider Kick shares Multi-Shot's and Aimed Shot's cooldown (category 2, 6 s)",
		shareCategory(1317257, 2643 /* Multi-Shot */, 20904 /* Aimed Shot */)},
}

func applyPatches() {
	for _, p := range patches {
		if err := p.Apply(); err != nil {
			panic(fmt.Sprintf("spelldata: patch %q: %v", p.Reason, err))
		}
	}
}

// The base points of the effect at the game files' EffectIndex index, from was to to, with no
// per-level gain so the number is the same at every level.
func setBase(id int32, index uint8, was, to float64) func() error {
	return func() error {
		s := Find(id)
		if s == Nil {
			return fmt.Errorf("spell %d is not in the store", id)
		}
		e := s.EffectAtIndex(index)
		if e == NilEffect {
			return fmt.Errorf("spell %d has no effect at index %d", id, index)
		}
		if e.BasePoints == to && e.PPL == 0 {
			return nil
		}
		if e.BasePoints != was {
			return fmt.Errorf("spell %d effect %d holds %v, expected %v", id, index, e.BasePoints, was)
		}
		e.BasePoints = to
		e.PPL = 0
		return nil
	}
}

// Its own cooldown on each spell; wasMs is the cooldown the rows are expected to hold now.
func setCooldown(ms, wasMs int32, ids ...int32) func() error {
	return func() error {
		for _, id := range ids {
			s := Find(id)
			if s == Nil {
				return fmt.Errorf("spell %d is not in the store", id)
			}
			if s.CooldownMs == ms {
				continue
			}
			if s.CooldownMs != wasMs {
				return fmt.Errorf("spell %d has a %d ms cooldown, expected %d", id, s.CooldownMs, wasMs)
			}
			s.CooldownMs = ms
		}
		return nil
	}
}

// Puts spell id in the cooldown category the others share, with their category cooldown, keeping
// its own cooldown: using it starts the shared cooldown on the others, and using one of them blocks
// it for the shared cooldown.
func shareCategory(id int32, others ...int32) func() error {
	return func() error {
		s := Find(id)
		if s == Nil {
			return fmt.Errorf("spell %d is not in the store", id)
		}
		var category int16
		var categoryMs int32
		for _, other := range others {
			o := Find(other)
			if o == Nil {
				return fmt.Errorf("spell %d is not in the store", other)
			}
			if o.Category == 0 || (category != 0 && o.Category != category) {
				return fmt.Errorf("spells %v do not share one cooldown category", others)
			}
			category, categoryMs = o.Category, o.CategoryCooldownMs
		}
		if s.Category == category && s.CategoryCooldownMs == categoryMs {
			return nil
		}
		if s.Category != 0 {
			return fmt.Errorf("spell %d is already in cooldown category %d", id, s.Category)
		}
		s.Category = category
		s.CategoryCooldownMs = categoryMs
		return nil
	}
}
