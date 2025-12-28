package main

type Piece struct {
	hp   int
	x    int // x coord on the board
	y    int // y coord on the board
	rot  int // rotation of piece given in 0 - 3 (or maybe more rotations should be possible?)
	team int // rotation of piece given in 0 - 3 (or maybe more rotations should be possible?)
}
