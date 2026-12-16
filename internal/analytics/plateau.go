package analytics

type PlateauStatus string

const (
	PlateauInsufficient PlateauStatus = "insufficient"
	Progressing         PlateauStatus = "progressing"
	OnPlateau           PlateauStatus = "plateau"
)

// PlateauPoint is a session with its M-07 status at that session.
type PlateauPoint struct {
	Point
	Status PlateauStatus
}

// Plateau is M-07 at every session; the last status is the current one.
func Plateau(points []Point) []PlateauPoint {
	out := make([]PlateauPoint, len(points))
	lastPR := -1 // index of the latest session that beat every earlier one
	var best int64
	for k, p := range points {
		switch {
		case k == 0:
			best = p.Value
		case p.Value > best:
			best, lastPR = p.Value, k
		}
		status := PlateauInsufficient
		switch {
		case k+1 < PlateauMinSessions:
		case lastPR > k-PlateauWindow:
			status = Progressing
		default:
			status = OnPlateau
		}
		out[k] = PlateauPoint{Point: p, Status: status}
	}
	return out
}
