// Package engine holds the sport rules shared by the server and the phone.
// It must stay pure: no clock, randomness, database or network.
package engine

type SportID string

const (
	Cricket    SportID = "cricket"
	Football   SportID = "football"
	Basketball SportID = "basketball"
	Volleyball SportID = "volleyball"
)

func Sports() []SportID {
	return []SportID{Cricket, Football, Basketball, Volleyball}
}
