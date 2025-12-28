package main

type Team int

const (
	Pending Team = iota
	Team_1
	Team_2
)

type Board struct {
	turn        Team
	board_state [][]*Piece
}

func get_initilized_board() Board {

	return Board{}
}
