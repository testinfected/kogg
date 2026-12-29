package mint_test

import (
	"testing"

	. "github.com/onsi/gomega"

	. "github.com/testinfected/kogg/internal/mint"
)

// coin is what the tests mint.
type coin struct {
	metal string
	value int
	year  int
	// mark is the mint mark, which only some coins have.
	mark *string
}

// The attributes of a coin.
var (
	metal    = NewAttribute[coin, string]()
	value    = NewAttribute[coin, int]()
	year     = NewAttribute[coin, int]()
	isMarked = NewAttribute[coin, string]()
)

// aCoin mints copper coins of value 1 from 2000, without a mint mark,
// unless told otherwise.
var aCoin = A(func(f *Facts[coin]) coin {
	c := coin{metal: f.Get(metal, "copper"), value: f.Get(value, 1), year: f.Get(year, 2000)}
	if f.Given(isMarked) {
		c.mark = new(f.Get(isMarked, ""))
	}
	return c
})

// purse is what the tests mint from a recipe that holds another: a purse
// holds coins made by the recipe of coins.
type purse struct {
	// keepsake is the coin kept apart from the others.
	keepsake coin
	// coins are the other coins, in the order they were put in.
	coins []coin
}

// The attributes of a purse.
var (
	keepsake = NewAttribute[purse, Order[coin]]()
	coins    = NewAttribute[purse, Order[[]coin]]()
)

// aPurse mints a purse whose keepsake is a coin as aCoin mints it, and
// which holds no other coin, unless told otherwise.
var aPurse = A(func(f *Facts[purse]) purse {
	return purse{keepsake: f.Mint(keepsake, aCoin), coins: f.Mint(coins, AListOf[coin]())}
})

// commemorative is the state of a silver coin of value 5, from 2026.
var commemorative State[coin] = func(o Order[coin]) Order[coin] {
	return o.ThatHas(metal, "silver").AndHas(value, 5).AndHas(year, 2026)
}

func TestMintsWhatTheRecipeMakesByDefault(t *testing.T) {
	g := NewWithT(t)

	c := Mint(aCoin)

	g.Expect(c).To(Equal(coin{metal: "copper", value: 1, year: 2000}))
}

func TestMintsWithTheFactsGivenInsteadOfTheDefaults(t *testing.T) {
	g := NewWithT(t)

	c := Mint(aCoin.ThatHas(metal, "silver"))

	g.Expect(c).To(Equal(coin{metal: "silver", value: 1, year: 2000}))
}

func TestThatGivesAFactLikeThatHas(t *testing.T) {
	g := NewWithT(t)

	c := Mint(aCoin.That(isMarked, "D").ThatHas(metal, "silver"))

	g.Expect(c.mark).To(HaveValue(Equal("D")))
	g.Expect(c.metal).To(Equal("silver"))
}

func TestAndGivesAFactAfterTheFirstClause(t *testing.T) {
	g := NewWithT(t)

	c := Mint(aCoin.ThatHas(metal, "silver").And(isMarked, "D"))

	g.Expect(c.metal).To(Equal("silver"))
	g.Expect(c.mark).To(HaveValue(Equal("D")))
}

func TestAndHasGivesAFactAfterTheFirstClause(t *testing.T) {
	g := NewWithT(t)

	c := Mint(aCoin.That(isMarked, "D").AndHas(metal, "silver"))

	g.Expect(c.mark).To(HaveValue(Equal("D")))
	g.Expect(c.metal).To(Equal("silver"))
}

func TestThatIsGivesTheFactsOfAState(t *testing.T) {
	g := NewWithT(t)

	c := Mint(aCoin.ThatIs(commemorative))

	g.Expect(c).To(Equal(coin{metal: "silver", value: 5, year: 2026}))
}

func TestAndIsGivesTheFactsOfAStateAfterTheFirstClause(t *testing.T) {
	g := NewWithT(t)

	c := Mint(aCoin.That(isMarked, "D").AndIs(commemorative))

	g.Expect(c).To(Equal(coin{metal: "silver", value: 5, year: 2026, mark: new("D")}))
}

func TestOrdersBranchedFromTheSameOrderAreIndependent(t *testing.T) {
	g := NewWithT(t)
	// The three facts of the state leave the order room to grow, where
	// branches could clash.
	base := aCoin.ThatIs(commemorative)

	gold := base.AndHas(metal, "gold")
	platinum := base.AndHas(metal, "platinum")

	g.Expect(Mint(gold).metal).To(Equal("gold"))
	g.Expect(Mint(platinum).metal).To(Equal("platinum"))
}

func TestRecipeTellsAFactNotGivenFromAZeroValue(t *testing.T) {
	g := NewWithT(t)

	unmarked := Mint(aCoin)
	blankMark := Mint(aCoin.That(isMarked, ""))

	g.Expect(unmarked.mark).To(BeNil())
	g.Expect(blankMark.mark).To(HaveValue(BeEmpty()))
}

func TestRecipeMintsTheOrderGivenForAFact(t *testing.T) {
	g := NewWithT(t)

	p := Mint(aPurse.ThatHas(keepsake, aCoin.ThatHas(metal, "silver")))

	g.Expect(p.keepsake).To(Equal(coin{metal: "silver", value: 1, year: 2000}))
}

func TestRecipeMintsTheOrderItHoldsByDefault(t *testing.T) {
	g := NewWithT(t)

	p := Mint(aPurse)

	g.Expect(p.keepsake).To(Equal(Mint(aCoin)))
	g.Expect(p.coins).To(BeNil())
}

func TestEachMintGetsAnOrderGivenForAFactMintedAnew(t *testing.T) {
	g := NewWithT(t)
	// The mark is a pointer: the only way two keepsakes could be shared.
	order := aPurse.ThatHas(keepsake, aCoin.That(isMarked, "D"))
	first, second := Mint(order), Mint(order)

	*first.keepsake.mark = "S"

	g.Expect(second.keepsake.mark).To(HaveValue(Equal("D")))
}

func TestRecipeMintsEachOrderOfAListGivenForAFactInItsPlace(t *testing.T) {
	g := NewWithT(t)

	p := Mint(aPurse.ThatHas(coins, AListOf(aCoin, aCoin.ThatHas(metal, "gold"))))

	g.Expect(p.coins).To(Equal([]coin{Mint(aCoin), Mint(aCoin.ThatHas(metal, "gold"))}))
}

func TestTheSameGivesTheValueItHolds(t *testing.T) {
	g := NewWithT(t)
	found := coin{metal: "bronze", value: 2, year: 1999}

	p := Mint(aPurse.ThatHas(keepsake, TheSame(found)))

	g.Expect(p.keepsake).To(Equal(found))
}
