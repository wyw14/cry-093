package dashboard

import "sort"

type Metric struct {
	UserID      string
	Completed   int
	Accepted    int
	Cancelled   int
	Reliability int
	Window      string
}
type Ranking struct {
	Window  string
	Entries []Metric
	Basis   string
}

func BuildRanking(window string, metrics []Metric) Ranking {
	out := append([]Metric(nil), metrics...)
	for i := range out {
		if out[i].Accepted > 0 {
			out[i].Reliability = out[i].Completed * 100 / out[i].Accepted
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Reliability == out[j].Reliability {
			return out[i].UserID < out[j].UserID
		}
		return out[i].Reliability > out[j].Reliability
	})
	return Ranking{Window: window, Entries: out, Basis: "completed/accepted * 100; cancelled is displayed separately"}
}
