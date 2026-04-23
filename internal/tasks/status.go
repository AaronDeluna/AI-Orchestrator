package tasks

import "ai-kanban/internal/model"

var allowedTransitions = map[model.TaskStatus]map[model.TaskStatus]struct{}{
	model.TaskStatusBacklog: {
		model.TaskStatusReadyForAI: {},
	},
	model.TaskStatusReadyForAI: {
		model.TaskStatusAIWorking: {},
	},
	model.TaskStatusAIWorking: {
		model.TaskStatusPRCreated: {},
		model.TaskStatusFailed:    {},
	},
	model.TaskStatusPRCreated: {
		model.TaskStatusHumanReview: {},
	},
	model.TaskStatusHumanReview: {
		model.TaskStatusDone: {},
	},
	model.TaskStatusFailed: {
		model.TaskStatusReadyForAI: {},
	},
}

func CanTransition(from, to model.TaskStatus) bool {
	if from == to {
		return true
	}
	next, ok := allowedTransitions[from]
	if !ok {
		return false
	}
	_, ok = next[to]
	return ok
}
