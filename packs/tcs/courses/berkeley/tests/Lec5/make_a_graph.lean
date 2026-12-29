example (x y : Fin 4) : (Berkeley.MyGraph.completeGraph (Fin 4)).adj x y = (x ≠ y) := rfl
