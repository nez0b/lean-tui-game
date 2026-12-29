# Berkeley CS 294-268: Lean for TCS

This is a graduate course in theoretical computer science, taken by proving it. You know
most of the theorems. The new part is stating them so that a machine can check them.

| Planet | You prove |
| --- | --- |
| Lec1, Lec2, PSet1 | logic, induction on numbers, lists and trees |
| Lec3, PSet2 | what automata do, and that two of them are correct |
| Lec4 | sensitivity ≤ decision tree depth ≤ n, with equality for AND |
| Lec5, PSet3 | D + 1 colours are enough, and short walks exist |
| Lec6 | detection, correction, erasures, the Hamming and Singleton bounds |
| Lec7 | insertion sort is correct in n² steps, and RSA decrypts |
| Lec8 | Subset Sum ⇒ Partition, and not-all-equal SAT ⇒ 3-colouring |

The planets follow the order of the lectures. Lec1 to PSet1 teach the language. After
that, each lecture is mostly independent of the others.

## How a mission is built

The lesson at the top explains the idea and lists the lemmas with their types. Below it
is a file with some steps left as `sorry`. In a long proof the routine lines are filled in
and the steps with an idea are yours. Read the filled-in lines too: they name the facts
you will use.

A mission may use what you proved in an earlier one. The `import` lines say which. The
definitions a topic needs are collected in modules such as `Voyage.Berkeley.Graph`, and
the lesson quotes the ones that matter.

A way to work that rarely fails:

1. Prove it on paper, in two or three sentences.
2. Put the cursor on the first `sorry` and read the goal.
3. Decide on the first move: `intro`, `cases`, `induction`, or `have` a known lemma.
4. When only arithmetic is left, try `omega`, `ring` or `simp`.

## Reading a statement

    theorem time_insertionSort_le_sq {α : Type} [LinearOrder α] (xs : List α) :
        (insertionSort xs).time ≤ xs.length * xs.length

Round brackets hold what you supply, in order. Curly brackets hold what Lean works out.
Square brackets, as in `[LinearOrder α]`, hold abilities that Lean looks up for a type:
here, that any two values can be compared. After the last colon stands the claim.

## The honest part

- The definitions come from the course. They are yours to doubt. A theorem is only as good
  as the definitions in it, so read them before you believe it.
- Some reference proofs are ours and not the course's. Those missions are marked
  unofficial. The ten exercises that the course left without a solution are among them.
- A few sentences in the lecture notes are wrong. The guides say what is right, and what
  the notes say.
- One mission holds two famous sentences that nobody expects you to prove today. It is
  optional, and it is not graded.
- Every graded solution uses only the three standard axioms of Lean: `propext`,
  `Classical.choice` and `Quot.sound`.

The course is by its authors at UC Berkeley, Spring 2026, under the MIT license.
