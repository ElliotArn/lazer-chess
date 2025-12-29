package main

import (
	"os"
	"fmt"
	"context"
	"encoding/json"
	"github.com/redis/go-redis/v9"
)

type Team int

const (
	Pending Team = iota
	Team_1
	Team_2
)

type Board struct {
	Turn        Team 		`json:"turn"`
	Size_x      int 		`json:"size_x"`
	Size_y      int	 		`json:"size_y"`
	Board_state [][]Piece	`json:"board_state"`
}

func initilize_board(size_x, size_y int) (Board, error) {

	var board Board

	board.Size_x = size_x
	board.Size_y = size_y

	board.Board_state = make([][]Piece, size_y)

	for j := range size_y {
		board.Board_state[j]= make([]Piece, size_x)

		for i := range size_x { 
			if j == 1 {
				board.Board_state[j][i] = &Mirror{BasePiece{10, i, j, 0, Team_1}, 0}
			} else if j == 6 {
				board.Board_state[j][i] = &Mirror{BasePiece{10, i, j, 0, Team_2}, 0}
			} else {
				board.Board_state[j][i] = nil
			}
		}
	}
	return board, nil
}

func save_board(ctx context.Context, rdb *redis.Client, boardID string, board Board) error {
    data, err := json.Marshal(board)
    if err != nil {
        return err
    }
    return rdb.Set(ctx, "board:"+boardID, data, 0).Err()
}

func load_board(ctx context.Context, rdb *redis.Client, boardID string) (Board, error) {

    var board Board
    
    data, err := rdb.Get(ctx, "board:"+boardID).Result()
    if err != nil {
		fmt.Println(err)
        return board, err
    }
    
    err = json.Unmarshal([]byte(data), &board)
    return board, err
}


func load_board_from_file(file_path string) (Board, error) {

    var board Board

	data, err := os.ReadFile(file_path)
	if err != nil {
		fmt.Println(err)
		return board, err
	}
    
    err = json.Unmarshal([]byte(data), &board)
    return board, err
}


func save_board_to_file(file_path string, board Board) error {

	data, err  := json.MarshalIndent(board, "", "  ")

	if err != nil {
		fmt.Println(err)
		return err
	}


	err = os.WriteFile("board.json", data, 0644)

	if err != nil {
		fmt.Println(err)
	}

    return err
}


func serialize_board(board Board) ([]byte, error) {
	return json.Marshal(board)
}

func visualize_board(board Board) {

}
