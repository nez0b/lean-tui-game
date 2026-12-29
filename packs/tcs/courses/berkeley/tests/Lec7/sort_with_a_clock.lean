#guard (Berkeley.TimeM.insert 3 [1, 2, 5, 7]).ret = [1, 2, 3, 5, 7]
#guard (Berkeley.TimeM.insert 3 [1, 2, 5, 7]).time = 3
#guard (Berkeley.TimeM.insert 9 [1, 2, 5, 7]).time = 4
#guard (Berkeley.TimeM.insert 0 [1, 2, 5, 7]).time = 1
#guard (Berkeley.TimeM.insertionSort [5, 4, 3, 2, 1]).ret = [1, 2, 3, 4, 5]
#guard (Berkeley.TimeM.insertionSort [5, 4, 3, 2, 1]).time = 10
#guard (Berkeley.TimeM.insertionSort [1, 2, 3, 4, 5]).time = 4
