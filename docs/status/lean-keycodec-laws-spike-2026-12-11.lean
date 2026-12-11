/-!
# keycodec v2 escape laws: an executable spec (Lean core only, no Mathlib)

Byte strings are modelled as `List Nat` (0x00 = 0, 0x01 = 1, 0x30 = 48, 0x31 = 49).
`ltB` is Go's `bytes.Compare(a, b) < 0`; `key` is the v2 key shape
`tag + Sep + Escape(col) + Sep + Escape(key)` from `metaengine/v4/keycodec/v2.go`.
-/

abbrev sep : Nat := 0

def escapeByte : Nat → List Nat
  | 0 => [1, 48]
  | 1 => [1, 49]
  | (b + 2) => [b + 2]

def Escape : List Nat → List Nat
  | [] => []
  | b :: r => escapeByte b ++ Escape r

def Unescape : List Nat → List Nat
  | [] => []
  | 1 :: 48 :: r => 0 :: Unescape r
  | 1 :: 49 :: r => 1 :: Unescape r
  | b :: r => b :: Unescape r

def joinSegs : List (List Nat) → List Nat
  | [] => []
  | s :: r => (sep :: Escape s) ++ joinSegs r

def key (tag : List Nat) (segs : List (List Nat)) : List Nat :=
  tag ++ joinSegs segs

def ltB : List Nat → List Nat → Bool
  | [], [] => false
  | [], _ :: _ => true
  | _ :: _, [] => false
  | a :: r, b :: s => if a < b then true else if b < a then false else ltB r s

def ltT : List (List Nat) → List (List Nat) → Bool
  | [], [] => false
  | [], _ :: _ => true
  | _ :: _, [] => false
  | a :: r, b :: s => if ltB a b then true else if ltB b a then false else ltT r s

#eval Escape [0, 1, 97]
#eval key [109, 50] [[97], [0, 98]]

/-! ## Unfolding lemmas -/

theorem escapeByte_two (b : Nat) (h : 2 ≤ b) : escapeByte b = [b] := by
  have hk : ∃ k, b = k + 2 := ⟨b - 2, by omega⟩
  cases hk with
  | intro k hk => subst hk; rfl

theorem unescape_pair0 (r : List Nat) : Unescape (1 :: 48 :: r) = 0 :: Unescape r := rfl

theorem unescape_pair1 (r : List Nat) : Unescape (1 :: 49 :: r) = 1 :: Unescape r := rfl

theorem unescape_cons (b : Nat) (r : List Nat) (hb : b ≠ 1) : Unescape (b :: r) = b :: Unescape r := by
  cases Nat.lt_or_ge b 2 with
  | inl _ =>
    have h0 : b = 0 := by omega
    subst h0
    rfl
  | inr _ =>
    have hk : ∃ k, b = k + 2 := ⟨b - 2, by omega⟩
    cases hk with
    | intro k hk => subst hk; rfl

/-! ## L1: `Unescape` is a left inverse of `Escape` (every input, not a sample) -/

theorem unescape_escape (s : List Nat) : Unescape (Escape s) = s := by
  induction s with
  | nil => rfl
  | cons b s ih =>
    rw [show Escape (b :: s) = escapeByte b ++ Escape s from rfl]
    cases Nat.lt_or_ge b 2 with
    | inl _ =>
      cases Nat.lt_or_ge b 1 with
      | inl _ =>
        have h0 : b = 0 := by omega
        subst h0
        show Unescape (1 :: 48 :: Escape s) = 0 :: s
        rw [unescape_pair0, ih]
      | inr _ =>
        have h1 : b = 1 := by omega
        subst h1
        show Unescape (1 :: 49 :: Escape s) = 1 :: s
        rw [unescape_pair1, ih]
    | inr hb =>
      rw [escapeByte_two b hb]
      show Unescape (b :: Escape s) = b :: s
      rw [unescape_cons b _ (by omega), ih]

/-! ## L2: escaped text never contains the separator -/

theorem escape_mem {s : List Nat} {b : Nat} (h : b ∈ Escape s) : b ≠ 0 := by
  induction s with
  | nil => cases h
  | cons c r ih =>
    rw [Escape, List.mem_append] at h
    cases h with
    | inr h => exact ih h
    | inl h =>
      cases Nat.lt_or_ge c 2 with
      | inl _ =>
        cases Nat.lt_or_ge c 1 with
        | inl _ =>
          have hc0 : c = 0 := by omega
          subst hc0
          simp only [escapeByte] at h
          simp at h
          omega
        | inr _ =>
          have hc1 : c = 1 := by omega
          subst hc1
          simp only [escapeByte] at h
          simp at h
          omega
      | inr hc =>
        rw [escapeByte_two c hc] at h
        simp at h
        omega

/-! ## L3: the separator is unforgeable, so a joined key decodes to exactly one tuple -/

def takeUntil0 : List Nat → List Nat
  | [] => []
  | b :: r => if b = 0 then [] else b :: takeUntil0 r

def from0 : List Nat → List Nat
  | [] => []
  | b :: r => if b = 0 then b :: r else from0 r

theorem takeUntil0_sep (u : List Nat) : takeUntil0 (sep :: u) = [] := by
  simp [takeUntil0]

theorem from0_sep (u : List Nat) : from0 (sep :: u) = sep :: u := by
  simp [from0]

theorem takeUntil0_append {x : List Nat} (y : List Nat) (hx : ∀ b ∈ x, b ≠ 0) :
    takeUntil0 (x ++ y) = x ++ takeUntil0 y := by
  induction x with
  | nil => rfl
  | cons b r ih =>
    have hr : ∀ c ∈ r, c ≠ 0 := fun c hc => hx c (List.mem_cons_of_mem _ hc)
    have hb := hx b List.mem_cons_self
    show takeUntil0 (b :: (r ++ y)) = b :: r ++ takeUntil0 y
    simp only [takeUntil0, ite_eq_right hb, ih hr, List.cons_append]

theorem from0_append {x : List Nat} (y : List Nat) (hx : ∀ b ∈ x, b ≠ 0) :
    from0 (x ++ y) = from0 y := by
  induction x with
  | nil => rfl
  | cons b r ih =>
    have hr : ∀ c ∈ r, c ≠ 0 := fun c hc => hx c (List.mem_cons_of_mem _ hc)
    have hb := hx b List.mem_cons_self
    show from0 (b :: (r ++ y)) = from0 y
    simp only [from0, ite_eq_right hb, ih hr]

theorem joinSegs_shape (t : List (List Nat)) : joinSegs t = [] ∨ ∃ q, joinSegs t = sep :: q := by
  cases t with
  | nil => exact Or.inl rfl
  | cons s r => exact Or.inr ⟨Escape s ++ joinSegs r, rfl⟩

theorem takeUntil0_shape {j : List Nat} (hj : j = [] ∨ ∃ q, j = sep :: q) : takeUntil0 j = [] := by
  cases hj with
  | inl h => subst h; rfl
  | inr h =>
    cases h with
    | intro q hq => subst hq; exact takeUntil0_sep q

theorem from0_shape {j : List Nat} (hj : j = [] ∨ ∃ q, j = sep :: q) : from0 j = j := by
  cases hj with
  | inl h => subst h; rfl
  | inr h =>
    cases h with
    | intro q hq => subst hq; exact from0_sep q

theorem prefix_split {x x' j j' : List Nat}
    (hx : ∀ b ∈ x, b ≠ 0) (hx' : ∀ b ∈ x', b ≠ 0)
    (hj : j = [] ∨ ∃ q, j = sep :: q) (hj' : j' = [] ∨ ∃ q, j' = sep :: q)
    (h : x ++ j = x' ++ j') : x = x' ∧ j = j' := by
  have ht := congrArg takeUntil0 h
  simp only [takeUntil0_append _ hx, takeUntil0_append _ hx', takeUntil0_shape hj,
    takeUntil0_shape hj', List.append_nil] at ht
  subst ht
  have hd := congrArg from0 h
  simp only [from0_append _ hx', from0_shape hj, from0_shape hj'] at hd
  exact ⟨rfl, hd⟩

theorem joinSegs_injective {a b : List (List Nat)} (h : joinSegs a = joinSegs b) : a = b := by
  induction a generalizing b with
  | nil =>
    cases b with
    | nil => rfl
    | cons s r => simp [joinSegs] at h
  | cons s t ih =>
    cases b with
    | nil => simp [joinSegs] at h
    | cons s' t' =>
      simp only [joinSegs, List.cons_append] at h
      injection h with _ h'
      have hs := prefix_split (x := Escape s) (x' := Escape s') (fun _ hb => escape_mem hb)
        (fun _ hb => escape_mem hb) (joinSegs_shape t) (joinSegs_shape t') h'
      have hu := congrArg Unescape hs.1
      rw [unescape_escape, unescape_escape] at hu
      rw [hu, ih hs.2]

/-! ## L4: keys sort in tuple order (the escape is order-preserving) -/

theorem ltB_cons_cons (a : Nat) (r : List Nat) (b : Nat) (s : List Nat) :
    ltB (a :: r) (b :: s) = if a < b then true else if b < a then false else ltB r s := rfl

theorem ltT_cons_cons (a : List Nat) (r : List (List Nat)) (b : List Nat) (s : List (List Nat)) :
    ltT (a :: r) (b :: s) = if ltB a b then true else if ltB b a then false else ltT r s := rfl

theorem ltB_antisymm {a b : List Nat} (h1 : ¬ (ltB a b = true)) (h2 : ¬ (ltB b a = true)) : a = b := by
  induction a generalizing b with
  | nil =>
    cases b with
    | nil => rfl
    | cons d s => simp [ltB] at h1 h2
  | cons c r ih =>
    cases b with
    | nil => simp [ltB] at h1 h2
    | cons d s =>
      rw [ltB_cons_cons] at h1 h2
      by_cases hcd : c < d
      · rw [ite_eq_left hcd] at h1
        simp at h1
      · by_cases hdc : d < c
        · rw [ite_eq_left hdc] at h2
          simp at h2
        · rw [ite_eq_right hcd, ite_eq_right hdc] at h1
          rw [ite_eq_right hdc, ite_eq_right hcd] at h2
          have hcd' : c = d := by omega
          subst hcd'
          rw [ih h1 h2]

theorem ltB_append_self (x u v : List Nat) : ltB (x ++ u) (x ++ v) = ltB u v := by
  induction x with
  | nil => rfl
  | cons a r ih =>
    show ltB (a :: (r ++ u)) (a :: (r ++ v)) = ltB u v
    simp only [ltB_cons_cons, Nat.lt_irrefl, ite_false]
    exact ih

theorem escapeByte_decides {c d : Nat} (h : c < d) (u v : List Nat) :
    ltB (escapeByte c ++ u) (escapeByte d ++ v) = true := by
  cases Nat.lt_or_ge c 2 with
  | inl _ =>
    cases Nat.lt_or_ge c 1 with
    | inl _ =>
      have hc0 : c = 0 := by omega
      subst hc0
      cases Nat.lt_or_ge d 2 with
      | inl _ =>
        have hd1 : d = 1 := by omega
        subst hd1
        show ltB (1 :: 48 :: u) (1 :: 49 :: v) = true
        simp only [ltB_cons_cons, Nat.lt_irrefl, ite_false]
        rw [ite_eq_left (by omega)]
      | inr hd =>
        rw [escapeByte_two d hd]
        show ltB (1 :: 48 :: u) (d :: v) = true
        rw [ltB_cons_cons, ite_eq_left (by omega)]
    | inr _ =>
      have hc1 : c = 1 := by omega
      subst hc1
      cases Nat.lt_or_ge d 2 with
      | inl _ => omega
      | inr hd =>
        rw [escapeByte_two d hd]
        show ltB (1 :: 49 :: u) (d :: v) = true
        rw [ltB_cons_cons, ite_eq_left (by omega)]
  | inr hc =>
    rw [escapeByte_two c hc]
    cases Nat.lt_or_ge d 2 with
    | inl _ => omega
    | inr hd =>
      rw [escapeByte_two d hd]
      show ltB (c :: u) (d :: v) = true
      rw [ltB_cons_cons, ite_eq_left h]

theorem escapeByte_head (c : Nat) : ∃ x xs, escapeByte c = x :: xs ∧ 0 < x := by
  cases Nat.lt_or_ge c 2 with
  | inl _ =>
    cases Nat.lt_or_ge c 1 with
    | inl _ =>
      have h0 : c = 0 := by omega
      subst h0
      exact ⟨1, [48], rfl, by decide⟩
    | inr _ =>
      have h1 : c = 1 := by omega
      subst h1
      exact ⟨1, [49], rfl, by decide⟩
  | inr hc => exact ⟨c, [], escapeByte_two c hc, by omega⟩

theorem escape_lt_append {c d : List Nat} (h : ltB c d = true) (v : List Nat) {u : List Nat}
    (hu : u = [] ∨ ∃ q, u = sep :: q) : ltB (Escape c ++ u) (Escape d ++ v) = true := by
  induction c generalizing d with
  | nil =>
    cases d with
    | nil => simp [ltB] at h
    | cons e t =>
      cases escapeByte_head e with
      | intro x hx =>
        cases hx with
        | intro xs hx =>
          cases hx with
          | intro hx hpos =>
            show ltB (Escape [] ++ u) (escapeByte e ++ Escape t ++ v) = true
            rw [hx]
            show ltB u (x :: (xs ++ Escape t ++ v)) = true
            cases hu with
            | inl h0 => subst h0; rfl
            | inr h1 =>
              cases h1 with
              | intro q hq =>
                subst hq
                rw [ltB_cons_cons, ite_eq_left hpos]
  | cons a r ih =>
    cases d with
    | nil => simp [ltB] at h
    | cons b s =>
      rw [ltB_cons_cons] at h
      by_cases hab : a < b
      · rw [ite_eq_left hab] at h
        show ltB ((escapeByte a ++ Escape r) ++ u) ((escapeByte b ++ Escape s) ++ v) = true
        rw [List.append_assoc, List.append_assoc]
        exact escapeByte_decides hab (Escape r ++ u) (Escape s ++ v)
      · rw [ite_eq_right hab] at h
        by_cases hba : b < a
        · rw [ite_eq_left hba] at h
          simp at h
        · rw [ite_eq_right hba] at h
          have hab' : a = b := by omega
          rw [hab']
          show ltB ((escapeByte b ++ Escape r) ++ u) ((escapeByte b ++ Escape s) ++ v) = true
          rw [List.append_assoc, List.append_assoc, ltB_append_self]
          exact ih h

theorem joinSegs_lt {a b : List (List Nat)} (h : ltT a b = true) : ltB (joinSegs a) (joinSegs b) = true := by
  induction a generalizing b with
  | nil =>
    cases b with
    | nil => simp [ltT] at h
    | cons d s =>
      show ltB [] (sep :: (Escape d ++ joinSegs s)) = true
      rfl
  | cons c t ih =>
    cases b with
    | nil => simp [ltT] at h
    | cons d s =>
      rw [ltT_cons_cons] at h
      show ltB (sep :: (Escape c ++ joinSegs t)) (sep :: (Escape d ++ joinSegs s)) = true
      rw [ltB_cons_cons]
      simp only [Nat.lt_irrefl, ite_false]
      by_cases hcd : ltB c d = true
      · rw [ite_eq_left hcd] at h
        exact escape_lt_append hcd (joinSegs s) (joinSegs_shape t)
      · rw [ite_eq_right hcd] at h
        by_cases hdc : ltB d c = true
        · rw [ite_eq_left hdc] at h
          simp at h
        · rw [ite_eq_right hdc] at h
          have hcd' : c = d := ltB_antisymm hcd hdc
          subst hcd'
          rw [ltB_append_self]
          exact ih h

theorem key_lt {a b : List (List Nat)} (tag : List Nat) (h : ltT a b = true) :
    ltB (key tag a) (key tag b) = true := by
  show ltB (tag ++ joinSegs a) (tag ++ joinSegs b) = true
  rw [ltB_append_self]
  exact joinSegs_lt h

/-! ## L5 (the live v1 defect, as a counterexample): the unescaped join collides -/

def v1 (a b : List Nat) : List Nat := a ++ sep :: b

example : v1 [97] (98 :: sep :: [99]) = v1 (97 :: sep :: [98]) [99] := rfl

example : ([97], 98 :: sep :: [99]) ≠ ((97 :: sep :: [98]), [99]) := by decide

#print axioms unescape_escape
#print axioms escape_mem
#print axioms joinSegs_injective
#print axioms escape_lt_append
#print axioms joinSegs_lt
#print axioms key_lt
