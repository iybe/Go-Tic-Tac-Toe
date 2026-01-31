package opponent

import (
	"go-tic-tac-toe/types"
	"go-tic-tac-toe/utils"
	"math/rand"
	"sort"
)

const (
	N_BEST_SCORES = 2
	MAX_DEPTH     = 9
)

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
		score := minimax(newPositions, 0, false, -999999, 999999)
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

func minimax(positions []types.PositionStatus, depth int, isMaximizing bool, alpha int, beta int) int {
	if depth >= MAX_DEPTH {
		return evaluateBoard(positions)
	}

	fator := len(positions) + 1
	if utils.IsWin(pOpponent, positions) {
		return fator - depth
	}
	if utils.IsWin(utils.GetOtherPlayer(pOpponent), positions) {
		return depth - fator
	}
	if utils.IsTie(positions) {
		return 0
	}

	if isMaximizing {
		bestScore := -999999
		for _, pos := range utils.GetValidPositions(positions) {
			newPositions := simulatePlay(pos, pOpponent, positions)
			score := minimax(newPositions, depth+1, false, alpha, beta)
			if score > bestScore {
				bestScore = score
			}
			alpha = max(alpha, score)
			if beta <= alpha {
				break
			}
		}
		return bestScore
	} else {
		bestScore := 999999
		for _, pos := range utils.GetValidPositions(positions) {
			newPositions := simulatePlay(pos, utils.GetOtherPlayer(pOpponent), positions)
			score := minimax(newPositions, depth+1, true, alpha, beta)
			if score < bestScore {
				bestScore = score
			}
			beta = min(beta, score)
			if beta <= alpha {
				break
			}
		}
		return bestScore
	}
}

func evaluateBoard(positions []types.PositionStatus) int {
	// Função de avaliação simples que retorna 0 para estados intermediários
	return 0
}

func simulatePlay(positionChosen int, player types.PositionStatus, positions []types.PositionStatus) []types.PositionStatus {
	copyArray := utils.GetSliceCopy(positions)
	copyArray[positionChosen] = player
	return copyArray
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
