package charts

// Problem is a mistake in charts.json, with the line it stands on and what to do about it.
type Problem struct {
	Line         int
	Reason, Next string
}

func (p *Problem) Error() string { return p.Reason }
