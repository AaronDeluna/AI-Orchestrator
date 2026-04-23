package tasks

import (
	"testing"

	"ai-kanban/internal/model"
)

func TestCanTransition(t *testing.T) {
	tests := []struct {
		name string
		from model.TaskStatus
		to   model.TaskStatus
		want bool
	}{
		{name: "backlog to ready", from: model.TaskStatusBacklog, to: model.TaskStatusReadyForAI, want: true},
		{name: "ready to ai working", from: model.TaskStatusReadyForAI, to: model.TaskStatusAIWorking, want: true},
		{name: "failed to ready", from: model.TaskStatusFailed, to: model.TaskStatusReadyForAI, want: true},
		{name: "done to ready", from: model.TaskStatusDone, to: model.TaskStatusReadyForAI, want: false},
		{name: "backlog to pr created", from: model.TaskStatusBacklog, to: model.TaskStatusPRCreated, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CanTransition(tt.from, tt.to); got != tt.want {
				t.Fatalf("CanTransition(%s, %s) = %v, want %v", tt.from, tt.to, got, tt.want)
			}
		})
	}
}
