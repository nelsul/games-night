package manaux

import "math/rand/v2"

// Two things a player may do on their turn before rolling:
//
//   - Tigrinho: bet some money on three dice (they don't move anyone). Three alike pay
//     5 times the bet (three 6s pay 10 times), two alike pay 70% of it, all different
//     lose it to the bank. Once per turn, at most 10% of what you have: betting it all
//     at the end of a match was a winning strategy. Like the real thing, the house wins in the
//     long run: on average a bet loses about 10%.
//   - Cofrinho CDB: put money away. It grows 2% at the start of each of your turns, but
//     every deposit locks the whole cofrinho: it opens at the start of your second turn
//     after the deposit. While it is locked it only opens to pay a debt, and then the bank
//     keeps 10% of it as a fee.

const (
	MinBet         = 10 * K
	MinDeposit     = 10 * K
	CofreRate      = 2  // percent, at the start of each of the owner's turns
	CofreLockTurns = 2  // own turns a deposit locks the cofrinho for
	CofreEarlyFee  = 10 // percent the bank keeps when a locked cofrinho is opened to pay a debt
)

// Tigrinho results.
const (
	BetJackpot = "jackpot" // three 6s
	BetTriple  = "triple"  // three alike
	BetPair    = "pair"    // two alike
	BetLose    = "lose"    // all different
)

// TigrinhoPayout is what a bet of stake returns on these three dice: the net change in
// the player's money (negative when they lose) and which result it was.
func TigrinhoPayout(d [3]int, stake int) (int, string) {
	switch {
	case d[0] == d[1] && d[1] == d[2] && d[0] == 6:
		return 10 * stake, BetJackpot
	case d[0] == d[1] && d[1] == d[2]:
		return 5 * stake, BetTriple
	case d[0] == d[1] || d[1] == d[2] || d[0] == d[2]:
		return stake * 7 / 10 / K * K, BetPair
	}
	return -stake, BetLose
}

// growCofre pays the cofrinho's yield and counts a turn of its lock; it runs when the
// owner's turn starts.
func (s *State) growCofre(p *Player) {
	if p.Cofre > 0 {
		y := p.Cofre * CofreRate / 100
		p.Cofre += y
		s.log(Event{Type: "cofre_yield", Player: p.ID, Amount: y, Space: p.At})
	}
	if p.CofreLock > 0 {
		p.CofreLock--
	}
}

func (s *State) bet(me *Player, amount int, rng *rand.Rand) error {
	if s.Phase != PhaseRoll {
		return ruleErr("O Tigrinho é antes de jogar os dados.")
	}
	if me.Bet {
		return ruleErr("Você já jogou no Tigrinho nesta vez.")
	}
	if amount < MinBet {
		return ruleErr("A aposta mínima é " + Reais(MinBet) + ".")
	}
	if amount > me.Cash {
		return ruleErr("Você não tem esse dinheiro.")
	}
	if mx := s.MaxBet(me); amount > mx {
		return ruleErr("A aposta máxima agora é " + Reais(mx) + ": 10% do seu patrimônio.")
	}
	d := [3]int{rng.IntN(6) + 1, rng.IntN(6) + 1, rng.IntN(6) + 1}
	net, kind := TigrinhoPayout(d, amount)
	me.Bet = true
	me.Cash += net // a lost bet goes to the bank: the house wins
	if kind == BetJackpot {
		me.Jackpots++
	}
	s.log(Event{Type: "tigrinho", Player: me.ID, Dice: d[:], Amount: net, Stake: amount, Text: kind, Space: me.At})
	return nil
}

// MaxBet is the biggest bet p may make: 10% of their worth (in steps of R$ 10 mil), and
// never less than the minimum bet.
func (s *State) MaxBet(p *Player) int {
	return max(MinBet, s.Worth(p.ID)/10/(10*K)*(10*K))
}

func (s *State) deposit(me *Player, amount int) error {
	if s.Phase != PhaseRoll {
		return ruleErr("Guarde no cofrinho antes de jogar os dados.")
	}
	if amount < MinDeposit {
		return ruleErr("O depósito mínimo é " + Reais(MinDeposit) + ".")
	}
	if amount > me.Cash {
		return ruleErr("Você não tem esse dinheiro.")
	}
	me.Cash -= amount
	me.Cofre += amount
	me.CofreLock = CofreLockTurns
	s.log(Event{Type: "deposit", Player: me.ID, Amount: amount, Space: me.At})
	return nil
}

// withdraw takes amount out of the cofrinho (everything when amount is 0).
func (s *State) withdraw(me *Player, amount int) error {
	if s.Phase != PhaseRoll && s.Phase != PhaseDone && s.Phase != PhaseDebt && s.Phase != PhaseBuy {
		return ruleErr("O cofrinho abre na sua vez, fora de leilões e da escolha de cartas.")
	}
	if me.Cofre == 0 {
		return ruleErr("O cofrinho está vazio.")
	}
	early := me.CofreLock > 0
	if early && s.Phase != PhaseDebt {
		return ruleErr("O cofrinho ainda está travado. Antes disso, só abre para pagar uma dívida, com multa de " + itoa(CofreEarlyFee) + "%.")
	}
	if amount <= 0 || amount > me.Cofre {
		amount = me.Cofre
	}
	fee := 0
	if early {
		fee = EarlyFee(amount)
	}
	me.Cofre -= amount
	me.Cash += amount - fee
	s.log(Event{Type: "withdraw", Player: me.ID, Amount: amount - fee, Stake: fee, Space: me.At})
	return nil
}

// EarlyFee is what the bank keeps when amount leaves a locked cofrinho.
func EarlyFee(amount int) int {
	return amount * CofreEarlyFee / 100
}
