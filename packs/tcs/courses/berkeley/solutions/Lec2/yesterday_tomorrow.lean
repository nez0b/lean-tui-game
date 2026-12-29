-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 2. MIT.
import Voyage.Berkeley.Warmup

/- # Yesterday of tomorrow

  `Day.next` and `Day.previous` are defined day by day with `match`. They undo
  each other, and the proof is to check all seven days.

  `cases d` gives seven goals. `cases d <;> rfl` closes each by computing.

  Constructors of an inductive type are different from each other by design.
  So `h : Day.sunday = Day.monday` is impossible, and `cases h` says so:
  it looks for a way the equation could hold, finds none, and is done.

  TODO: prove all three.
-/

open Berkeley

theorem nextPreviousIsToday (d : Day) : d.next.previous = d := by
  cases d <;> rfl

theorem previousNextIsToday (d : Day) : d.previous.next = d := by
  cases d <;> rfl

theorem sunday_ne_monday : Day.sunday ≠ Day.monday := by
  intro h
  cases h
