#guard genericAdd 2 3 = 5
#guard genericAdd (-2 : Int) 7 = 5
#guard square 7 = 49
#guard square (-3 : Int) = 9
#guard sumSeq square 0 = 0
#guard sumSeq square 3 = 14
#guard sumSeq (fun k => k) 10 = 55
#guard sumSeq (fun _ => (2 : Int)) 4 = 10
