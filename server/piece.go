package main

type Piece interface {

}

type BasePiece struct {
	Hp   int	`json:"hp"`
	X    int	`json:"x"`
	Y    int	`json:"y"`
	Rot  int	`json:"rot"`
	Team Team   `json:"team"`
}

type Mirror struct {
	BasePiece
	Mirror_facing int `json:"mirror_facing"`
}

type DoubleMirror struct {
	BasePiece
	Mirror1_facing int
	Mirror2_facing int
}
