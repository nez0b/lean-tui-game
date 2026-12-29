example {V : Type} (G : Berkeley.MyGraph V) : G.connSetoid.r = G.Reachable := rfl
example {V : Type} (G : Berkeley.MyGraph V) (v : V) : G.compOf v = Quotient.mk G.connSetoid v := rfl
