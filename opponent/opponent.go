package opponent

import (
	"math/rand"
	"sort"
	"tic-tac-toe/types"
	"tic-tac-toe/utils"
)

const N_BEST_SCORES = 2

var pOpponent = types.P_2

type Opponent struct {
}

func CreateOpponent() *Opponent {
	return &Opponent{}
}

func (o *Opponent) CanPlay(positions []types.PositionStatus) (positionChosen int) {
	type ScorePosition struct {
		Score    int
		Position int
	}

	var scorePositions []ScorePosition

	for _, pos := range utils.GetValidPositions(positions) {
		newPositions := simulatePlay(pos, pOpponent, positions)
		score := minimax(newPositions, 0, false)
		scorePositions = append(scorePositions, ScorePosition{Score: score, Position: pos})
	}

	// Ordenar os resultados pelo score em ordem decrescente
	sort.Slice(scorePositions, func(i, j int) bool {
		return scorePositions[i].Score > scorePositions[j].Score
	})

	// Selecionar os N_BEST_SCORES melhores resultados
	bestScores := scorePositions
	if len(scorePositions) > N_BEST_SCORES {
		bestScores = scorePositions[:N_BEST_SCORES]
	}

	// Escolher aleatoriamente entre os melhores resultados
	chosen := bestScores[rand.Intn(len(bestScores))]

	return chosen.Position
}

func minimax(positions []types.PositionStatus, depth int, isMaximizing bool) int {
	//quando aumentar o tamanho alterar esse 10
	if utils.IsWin(pOpponent, positions) {
		return 10 - depth
	}
	if utils.IsWin(utils.GetOtherPlayer(pOpponent), positions) {
		return depth - 10
	}
	if utils.IsTie(positions) {
		return 0
	}

	if isMaximizing {
		bestScore := -999999
		for _, pos := range utils.GetValidPositions(positions) {
			newPositions := simulatePlay(pos, pOpponent, positions)
			score := minimax(newPositions, depth+1, false)
			if score > bestScore {
				bestScore = score
			}
		}
		return bestScore
	} else {
		bestScore := 999999
		for _, pos := range utils.GetValidPositions(positions) {
			newPositions := simulatePlay(pos, utils.GetOtherPlayer(pOpponent), positions)
			score := minimax(newPositions, depth+1, true)
			if score < bestScore {
				bestScore = score
			}
		}
		return bestScore
	}
}

func simulatePlay(positionChosen int, player types.PositionStatus, positions []types.PositionStatus) []types.PositionStatus {
	copyArray := utils.GetSliceCopy(positions)
	copyArray[positionChosen] = player
	return copyArray
}
