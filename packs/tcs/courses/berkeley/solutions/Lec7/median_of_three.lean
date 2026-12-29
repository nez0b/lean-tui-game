-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 7. MIT.
import Voyage.Berkeley.TimeM

/- # The middle one

  `median3` finds the middle of three values with two or three comparisons. It
  is a decision tree, like those in Lecture 4:

                      a ≤ b ?
                 yes /       \ no
              b ≤ c ?         a ≤ c ?
             yes/  \no       yes/  \no
               b   a ≤ c ?     a   b ≤ c ?
                   yes/ \no        yes/ \no
                     c   a           c   b

  Its depth is 3, and that is the bound on the time. The proof has the shape of
  the tree: split on the question, then on the next one, down to a leaf.

      isMedian x a b c := x lies between two of the three values

  This works for any type with a linear order, not only for numbers.

  Useful fact:
  - `le_of_not_ge : ¬ a ≤ b → b ≤ a`

  TODO: finish the leaves of the first proof. Then do the splits yourself.
-/

namespace Berkeley.TimeM

variable {α : Type} [LinearOrder α]

#eval median3 3 6 9
#eval median3 9 6 3

theorem median3_correct (a b c : α) :
    isMedian (⟪median3 a b c⟫) a b c := by
  simp only [median3, isMedian]
  by_cases h1 : a ≤ b
  · by_cases h2 : b ≤ c
    · simp [h1, h2]
    · by_cases h3 : a ≤ c
      · simp [h1, h2, h3]
      · simp [h1, h2, h3]
  · by_cases h2 : a ≤ c
    · simp [h1, h2]
    · by_cases h3 : b ≤ c
      · simp [h1, h2, h3]
      · have hba : b ≤ a := le_of_not_ge h1
        have hcb : c ≤ b := le_of_not_ge h3
        simp [h1, h2, h3, hba, hcb]

theorem median3_time (a b c : α) : (median3 a b c).time ≤ 3 := by
  by_cases h1 : a ≤ b
  · by_cases h2 : b ≤ c
    · simp [median3, h1, h2]
    · by_cases h3 : a ≤ c
      · simp [median3, h1, h2, h3]
      · simp [median3, h1, h2, h3]
  · by_cases h2 : a ≤ c
    · simp [median3, h1, h2]
    · by_cases h3 : b ≤ c
      · simp [median3, h1, h2, h3]
      · simp [median3, h1, h2, h3]

end Berkeley.TimeM
