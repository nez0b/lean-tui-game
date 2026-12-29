# Problem Set 1: numbers and lists

The first half repeats the logic of Lecture 2, so that your hands learn it. The second
half is induction, first on numbers and then on lists.

## Two kinds of data, one kind of proof

    a number is      0     or   n + 1
    a list is        []    or   x :: xs

    to prove P for all numbers:   P 0    and   P n  → P (n + 1)
    to prove P for all lists:     P []   and   P xs → P (x :: xs)

```lean
def countDown : Nat → List Nat
  | 0 => []
  | n + 1 => n :: countDown n

theorem countDown_length (n : Nat) : (countDown n).length = n := by
  induction n with
  | zero => rfl
  | succ n ih =>
    rw [countDown, List.length_cons, ih]
```

Read the goal after each rewrite. `rw [countDown]` unfolds the definition once.
`List.length_cons` says that a list with one more element is longer by one. Then `ih`
fits, and nothing is left.

## Finding a lemma

You will need facts that somebody has already proved. There are three ways to find them.

- Guess the name. Names describe the statement: `Nat.add_comm`, `Nat.mul_succ`,
  `List.length_append`.
- Ask with `exact?`. It searches for a lemma that closes the goal.
- Ask with `rw?`. It lists rewrites that apply to the goal.

```lean
example (a b c : Nat) : a + b + c = c + (a + b) := by
  rw [Nat.add_comm]
```

`Nat.add_comm` without arguments rewrites the first sum it finds, and that is the outer
one. If it picks the wrong place, say which one you mean: `rw [Nat.add_comm a b]`.

## Subtraction on ℕ

`3 - 5 = 0` in `ℕ`. A formula such as `n * (n - 1)` is correct for all `n`, also for
`n = 0`, but `ring` does not understand that minus sign. In the step of an induction,
`n` has become `n + 1`, and `n + 1 - 1` simplifies to `n`. The trouble goes away there.

```lean
example (n : Nat) : (n + 1) * (n + 1 - 1) = n * n + n := by
  rw [Nat.add_sub_cancel, Nat.add_mul, Nat.one_mul]
```

## The boss

Reversing a list twice gives the list back. Try it directly and you will get stuck on
the reverse of an append. So prove a lemma about that first. When an induction gets
stuck, the stuck goal tells you which lemma is missing.
