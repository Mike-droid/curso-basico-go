package main

import "fmt"

type ServerState int

const (
	Idle ServerState = iota // default value
	Connected
	Error
	Retrying
)

var stateName = map[ServerState]string {
	Idle: "Idle",
	Connected: "Connected",
	Error: "Error",
	Retrying: "Retrying",
}

func verifyNetwork(server ServerState) ServerState {
	switch server {
		case Idle:
			return Connected
		case Connected, Retrying:
			return Idle
		case Error:
			return Error
		default:
			panic(fmt.Sprintf("Invalid server state: %d", server))
	}
}

// Método que se llama String y es de tipo ServerState
func (serverState ServerState) String() string {
	return stateName[serverState]
}

func main() {
	serverNetwork := verifyNetwork(Idle)
	fmt.Println(serverNetwork)

	serverNetwork2 := verifyNetwork(Connected)
	fmt.Println(serverNetwork2)

	serverNetwork3 := verifyNetwork(Retrying)
	fmt.Println(serverNetwork3)

	serverNetwork4 := verifyNetwork(Error)
	fmt.Println(serverNetwork4)
}
