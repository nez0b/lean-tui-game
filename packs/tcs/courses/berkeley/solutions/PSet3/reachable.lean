-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Problem Set 3. MIT.
import Voyage.Berkeley.Graph

/- # You can get there from here

  `Reachable u v` says that some walk from u to v exists:

      def Reachable (u v : V) : Prop := Nonempty (Walk u v)

  `Nonempty T` means "T has at least one element", without saying which. You
  prove it with `⟨t⟩` and open it with `intro ⟨p⟩` or `obtain ⟨p⟩ := h`.

      reflexive    stay where you are            Walk.nil
      transitive   one walk, then the other      p.append q
      symmetric    walk back

  Walking back needs induction, because a walk is built from the front:

      there   a ──h──▶ v ──────rest──────▶ b
      back    b ──────ih──────▶ v ──G.symm h──▶ a

  TODO: prove that reachability is an equivalence relation, in three steps.
-/

universe u

namespace Berkeley.MyGraph

variable {V : Type u} {G : MyGraph V}

theorem reachable_refl (u : V) : G.Reachable u u := by
  exact ⟨Walk.nil⟩

theorem reachable_trans {a b c : V} :
    G.Reachable a b → G.Reachable b c → G.Reachable a c := by
  intro ⟨p⟩ ⟨q⟩
  exact ⟨p.append q⟩

theorem reachable_symm {a b : V} :
    G.Reachable a b → G.Reachable b a := by
  intro ⟨p⟩
  induction p with
  | nil =>
    exact ⟨Walk.nil⟩
  | cons h_adj p_rest ih =>
    obtain ⟨q⟩ := ih
    exact ⟨q.append (Walk.cons (G.symm h_adj) Walk.nil)⟩

end Berkeley.MyGraph
