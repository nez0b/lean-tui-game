-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 3. MIT.
import Mathlib.Tactic

/-! Full binary trees, for Lecture 3. -/

namespace Berkeley

/-- A full binary tree: every node has exactly two children. -/
inductive myTree where
  | leaf : myTree
  | node : myTree → myTree → myTree

namespace myTree

/-- The number of leaves. -/
def leaves : myTree → Nat
  | leaf => 1
  | node t₁ t₂ => leaves t₁ + leaves t₂

/-- The number of internal nodes. -/
def internals : myTree → Nat
  | leaf => 0
  | node t₁ t₂ => internals t₁ + internals t₂ + 1

end myTree
end Berkeley
