package owned

type state struct{ n int }

func count(s *state) int { return s.n }
