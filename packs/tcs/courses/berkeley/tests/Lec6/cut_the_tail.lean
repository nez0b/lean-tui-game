-- The statement contains proofs, which the contract tool cannot print, so it is checked here.
example {α : Type*} [DecidableEq α] {n : ℕ} (d : ℕ) (hd : 1 ≤ d) (hdn : d ≤ n)
    (u v : Berkeley.Codeword n α) (h_dist : hammingDist u v ≥ d) (h_neq : u ≠ v) :
    Berkeley.project (n - d + 1) (by omega) u ≠ Berkeley.project (n - d + 1) (by omega) v :=
  Berkeley.project_ne_of_large_dist d hd hdn u v h_dist h_neq
#print axioms Berkeley.project_ne_of_large_dist
