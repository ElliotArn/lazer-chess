package main

func main() {
	board, _ := initilize_board(8, 8)
	serialize_board(board)
	run_server()
}
