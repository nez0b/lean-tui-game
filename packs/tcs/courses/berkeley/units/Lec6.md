# Lecture 6: error-correcting codes

You send a word of `n` symbols. Some arrive wrong. If the words you are allowed to send
are far apart, the receiver can still tell which one you meant.

| On paper | In Lean |
| --- | --- |
| a word in Σⁿ | `u : Codeword n α`, a function `Fin n → α` |
| a code C ⊆ Σⁿ | `C : Code n α`, a `Finset` of words |
| Δ(u, v) | `hammingDist u v`, the number of positions that differ |
| minimum distance d | `hasMinDist C d` |
| ball B(u, r) | `hammingBall u r` |
| volume of a ball | `ballVol n r q` |

## Small codes can be checked

```lean
import Voyage.Berkeley.Codes

namespace Berkeley

#guard hammingDist ![0, 1, 1, 0] ![0, 1, 0, 1] = 2
#guard (parityCode 3).card = 4
#guard hammingCode74.card = 16
#guard ballVol 7 1 2 = 8
```

16 · 8 = 128 = 2⁷. So the balls of radius 1 around the 16 words of the Hamming code fill
the whole space, and no two of them overlap. A code like this is called perfect.

## What a distance of d buys

    detect errors      up to d - 1       a wrong word is not another codeword
    correct errors     up to (d - 1)/2   the balls do not meet
    fill in erasures   up to d - 1       you know which positions are missing

The first one is the definition of d, read slowly. The second one rests on the triangle
inequality. Here is the step that matters.

```lean
import Voyage.Berkeley.Codes

example {n : ℕ} (u v r : Fin n → Bool) (h1 : hammingDist u r ≤ 1)
    (h2 : hammingDist r v ≤ 1) : hammingDist u v ≤ 2 := by
  have h := hammingDist_triangle u r v
  omega
```

If a received word were close to two codewords, they would be close to each other. Get
that fact with `have`, and `omega` does the rest.

The notes say that erasures are exactly twice as easy as errors. That is right for odd
d. For d = 4 you can correct 1 error but fill in 3 erasures.

## Two upper bounds on the size of a code

- Hamming: disjoint balls must fit into the space, so |C| · ballVol ≤ qⁿ.
- Singleton: cut off the last d - 1 symbols. The words stay different, so |C| ≤ qⁿ⁻ᵈ⁺¹.

Both proofs count a set in two ways. The Lean tools are:

    Finset.card_biUnion            the size of a disjoint union is the sum of the sizes
    Finset.card_le_card            a subset is not larger
    Finset.card_le_card_of_injOn   an injective map does not make a set larger

One more correction. The notes say that the perfect codes are the trivial ones, the
Hamming codes and the Golay codes. Repetition codes of odd length belong on the list too.
