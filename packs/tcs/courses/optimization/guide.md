# Online learning and optimization

You know these theorems. The aim of this course is to own them in Lean: state each
one precisely, and prove it down to the axioms, with nothing important assumed.

    Convexity ──┬──▶ Regret ──┬──▶ Minimax
                │             │
                ├─────────────┴──▶ Descent
                │
                └──▶ Mirror

| Planet | You prove |
| --- | --- |
| Convexity | the first-order condition, Jensen, the descent lemma |
| Regret | projected online gradient descent has regret at most D·G·√T |
| Descent | rate L‖x₀ - u‖²/(2T), and rate (1 - μ/L)^T for strong convexity |
| Minimax | von Neumann's theorem, for every finite real matrix |
| Mirror | the regret bound of mirror descent, in any norm |

A mission may use everything you proved before it. The `import` lines at the top say
which results it needs.

## How the missions are built

The lesson at the top explains the mathematics, then lists the lemmas with their
types. In the proof, routine arithmetic is filled in and the steps with an idea in
them are left as `sorry`. Read the filled-in lines too: they set up names that you
will use.

A good way to work:

1. Do the proof on paper, in one or two lines.
2. Put the cursor on the first `sorry` and read the goal.
3. State the facts you want with `have h := some_lemma ...`, and look at each `h`.
4. When the facts are on the table, close with `linarith`, `ring` or `exact`.

## Reading a statement

    theorem pogd_regret {K : Set E} (hK : Convex ℝ K) {D G : ℝ} (hD : 0 < D) ...

Curly brackets mark arguments that Lean finds by itself. Round brackets mark the ones
you supply, in order. Square brackets, as in `[CompleteSpace E]`, are facts about the
type that Lean looks up. A name such as `hK` is a proof, and you pass it like any
other argument.

## The honest part

A formal proof forces you to say what you assumed. Here is the list for this course.

- `E` is a complete real inner product space where gradients or projections appear.
  It may be infinite dimensional.
- Losses are differentiable at the points of `K`. The bounds are about gradients, not
  subgradients.
- Constants that appear in a denominator are positive: `0 < G`, `0 < L`, `0 < μ`.
- Algorithms are described by hypotheses such as `hx : ∀ t, x (t + 1) = ...`. For the
  projected method, `run_exists` proves that such a run exists.
- Rates compare with an arbitrary point `u`. A minimizer is one possible choice.

Every solution is checked to use only Lean's three standard axioms.
