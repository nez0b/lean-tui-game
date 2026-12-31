package lean

// trouble is a way the browser's Lean can fail that says nothing about the
// player's proof.
type trouble int

const (
	outOfStack trouble = iota // Lean itself reported that the browser's stack was full
	crashed                   // the whole of Lean stopped
)

// remedy is what to do about it.
type remedy int

const (
	again   remedy = iota // check once more; the browser may have sped the code up, which also needs less stack
	restart               // start Lean afresh first, about a second
	giveUp                // tell the player that this is a limit of the browser
)

// recoverFrom decides what happens after the tries-th failed attempt at one
// check, counting from 1. More attempts rescue more proofs, but a proof that
// can never fit keeps the player waiting for each of them.
func recoverFrom(t trouble, tries int) remedy {
	switch {
	case tries >= 3:
		return giveUp
	case t == crashed || tries == 2:
		return restart
	default:
		return again
	}
}
