package projctx

// Status counts the facts on each rung and the facts retired by moving up.
type Status struct {
	Approved map[Rung]int `json:"approved"`
	Pending  map[Rung]int `json:"pending"`
	Machine  int          `json:"machine"`
	// Retired counts the facts retired by moving up, by the rung they left
	// by; RetiredTotal is their sum.
	Retired      map[Rung]int `json:"retired"`
	RetiredTotal int          `json:"retired_total"`
}

// Status reads the counts.
func (s Store) Status() (Status, error) {
	st := Status{Approved: map[Rung]int{}, Pending: map[Rung]int{}, Retired: map[Rung]int{}}
	approved, err := s.Approved()
	if err != nil {
		return st, err
	}
	for _, f := range approved {
		st.Approved[f.Rung]++
	}
	pending, err := s.Pending()
	if err != nil {
		return st, err
	}
	for _, f := range pending {
		st.Pending[f.Rung]++
	}
	machine, _ := s.Machine()
	st.Machine = len(machine)
	retired, err := s.RetiredFacts()
	if err != nil {
		return st, err
	}
	for _, r := range retired {
		st.Retired[r.Rung]++
	}
	st.RetiredTotal = len(retired)
	return st, nil
}
