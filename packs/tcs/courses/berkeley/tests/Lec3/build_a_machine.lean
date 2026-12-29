def allWords : Nat → List (List Bit)
  | 0 => [[]]
  | n + 1 => [] :: (allWords n).flatMap fun w => [O :: w, I :: w]

def hasDoubleI : List Bit → Bool
  | I :: I :: _ => true
  | _ :: w => hasDoubleI w
  | [] => false

#guard accepts endsWithI [O, I, O, I]
#guard !accepts endsWithI [I, O]
#guard !accepts endsWithI []
#guard (allWords 6).all fun w => accepts endsWithI w == (w.getLast? == some I)
#guard accepts evenIs []
#guard !accepts evenIs [I, O, O]
#guard (allWords 6).all fun w => accepts evenIs w == (w.count I % 2 == 0)
#guard accepts noDoubleI [I, O, I]
#guard !accepts noDoubleI [O, I, I, O]
#guard (allWords 6).all fun w => accepts noDoubleI w == !hasDoubleI w
