package enums

import "fmt"

type ServerState int

const (
	StateIdle ServerState = iota
	StateConnected
	StateError
	StateRetrying
)

var stateName = map[ServerState]string{
	StateIdle:      "Idle",
	StateConnected: "Connected",
	StateError:     "Error",
	StateRetrying:  "Retrying",
}

func (s *ServerState) String() string {
	if name, ok := stateName[*s]; ok {
		return name
	}
	return "Unknown"
}

func transition(s ServerState) ServerState {
	switch s {
	case StateIdle:
		return StateConnected
	case StateConnected:
		return StateRetrying
	case StateError:
		return StateIdle
	case StateRetrying:
		return StateConnected
	default:
		return StateIdle
	}
}

func TEnums() {
	ns := transition(StateIdle)

	fmt.Println(&ns)

	ns2 := transition(ns)
	fmt.Println(&ns2)
}
