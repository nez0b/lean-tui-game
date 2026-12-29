-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 1. MIT.
import Mathlib.Tactic

/- # Types of your own

  There are two basic ways to build a type.

      structure  =  this AND that       a rectangle has a width and a height
      inductive  =  this OR that        a day is sunday, or monday, or ...

  To use a structure, take a field: `r.width`. To use an inductive type, say
  what to do in each case with `match`.

  Because `Day` has exactly seven constructors, a claim about every day can be
  proved by looking at seven cases. `cases d` makes the cases. Writing
  `t1 <;> t2` runs `t2` on every goal that `t1` leaves behind.

  TODO: finish the three definitions, then prove that a week is seven days.
-/

structure Rectangle where
  width : Nat
  height : Nat

namespace Rectangle

def area (r : Rectangle) : Nat :=
  r.width * r.height

def perimeter (r : Rectangle) : Nat :=
  2 * (r.width + r.height)

end Rectangle

inductive Day where
  | sunday | monday | tuesday | wednesday | thursday | friday | saturday
deriving Repr, DecidableEq

namespace Day

def nextDay (day : Day) : Day :=
  match day with
  | sunday => monday
  | monday => tuesday
  | tuesday => wednesday
  | wednesday => thursday
  | thursday => friday
  | friday =>
    saturday
  | saturday =>
    sunday

theorem seven_days_make_a_week (d : Day) :
    d.nextDay.nextDay.nextDay.nextDay.nextDay.nextDay.nextDay = d := by
  cases d <;> rfl

end Day
