-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Problem Set 1. MIT.
import PSet1.list_lengths

/- # Reversal

      myRev []        = []
      myRev (x :: xs) = myRev xs ++ [x]

  Reversing a glued list swaps the two parts, like taking off shoes and socks:

      myRev ([1,2] ++ [3,4])  =  [4,3,2,1]  =  myRev [3,4] ++ myRev [1,2]

  Length also survives reversal. That proof uses your own `len_append`, which
  is imported here from the mission "Length survives":

  - `len_append L M : myLen (L ++ M) = myLen L + myLen M`
  - `List.append_assoc : as ++ bs ++ cs = as ++ (bs ++ cs)`

  Which list should you induct on? The one that `myRev` and `++` take apart.

  TODO: prove both.
-/

open Berkeley

theorem rev_append {α : Type} (L M : List α) :
    myRev (L ++ M) = myRev M ++ myRev L := by
  induction L with
  | nil =>
    simp [myRev]
  | cons x xs ih =>
    simp [myRev, ih, List.append_assoc]

theorem len_rev {α : Type} (L : List α) :
    myLen (myRev L) = myLen L := by
  induction L with
  | nil =>
    simp [myRev, myLen]
  | cons x xs ih =>
    simp [myRev, myLen, len_append, ih, Nat.add_comm]
