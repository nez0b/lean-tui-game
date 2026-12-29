# Lecture 7: counting steps, and RSA

## A program that knows its cost

A value of type `TimeM ℕ α` is a result together with a number of steps.

    ✓                  spend one step
    return a           the result is a, at no extra cost
    let x ← m          run m, call its result x, and add its cost
    ⟪m⟫  and  m.time    the result of m, and its cost

```lean
import Voyage.Berkeley.TimeM

namespace Berkeley.TimeM

/-- Walk along a list and add up its entries, one step for each. -/
def total : List ℕ → TimeM ℕ ℕ
  | [] => return 0
  | x :: xs => do
    let s ← total xs
    ✓
    return x + s

#guard ⟪total [3, 1, 4]⟫ = 8
#guard (total [3, 1, 4]).time = 3

theorem total_time (xs : List ℕ) : (total xs).time = xs.length := by
  induction xs with
  | nil => rfl
  | cons x xs ih => simp [total, ih]
```

Correctness and cost are separate theorems about the same program. The simp lemmas
`ret_bind` and `time_bind` split them: the first forgets the cost, the second adds it.

One warning. Lean counts the ticks you write, not the work you do. If you forget a `✓`,
the theorem is still true, but it is about a program that hides its bill. Read the
program before you believe the bound.

## RSA

    n = p · q        public
    e                public
    d                secret, with e · d = 1 + k · (p - 1) · (q - 1)

    encrypt m = mᵉ mod n        decrypt c = cᵈ mod n

The claim is that `decrypt (encrypt m) = m`, so `mᵉᵈ = m` modulo `n`. In Lean the integers
modulo `n` are the type `ZMod n`, and "equal modulo n" is a plain `=` there.

```lean
import Mathlib.FieldTheory.Finite.Basic

example (p : ℕ) [Fact p.Prime] (x : ZMod p) (hx : x ≠ 0) : x ^ (p - 1) = 1 :=
  ZMod.pow_card_sub_one_eq_one hx

example : (2 : ZMod 7) ^ 6 = 1 := by decide
```

`Fact p.Prime` puts the primality of `p` where Lean finds it without being told.

The proof has three parts.

    modulo p     m = 0, or Fermat: m^(p-1) = 1, so m^(1 + multiple) = m
    modulo q     the same
    modulo pq    p and q are coprime, so the two congruences combine

No case is skipped: the theorem also covers messages that share a factor with `n`. It says
that decryption works. It says nothing about security, which rests on factoring being
hard, and nobody has proved that.
