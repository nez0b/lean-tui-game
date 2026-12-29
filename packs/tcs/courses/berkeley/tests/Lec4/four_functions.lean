#guard OR ![false, true, false]
#guard !OR ![false, false, false]
#guard AND ![true, true, true]
#guard !AND ![true, true, false]
#guard PARITY ![true, true, true]
#guard !PARITY ![true, true, false]
#guard MAJORITY ![true, true, false]
#guard !MAJORITY ![true, false, false]
#guard !MAJORITY ![true, true, false, false]
example : ∀ x : BoolInput 4, OR x = (x 0 || x 1 || x 2 || x 3) := by decide
example : ∀ x : BoolInput 4, AND x = (x 0 && x 1 && x 2 && x 3) := by decide
example : ∀ x : BoolInput 4, PARITY x = (x 0 ^^ x 1 ^^ x 2 ^^ x 3) := by decide
example : ∀ x : BoolInput 3, MAJORITY x = (x 0 && x 1 || x 0 && x 2 || x 1 && x 2) := by decide
