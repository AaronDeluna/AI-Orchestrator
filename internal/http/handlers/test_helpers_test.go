package handlers

import (
	"context"

	"ai-kanban/internal/model"

	"github.com/google/uuid"
)

type txManagerMock struct{}

func (txManagerMock) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

type taskStoreMock struct {
	task model.Task
}

func (m *taskStoreMock) GetTaskByID(_ context.Context, id uuid.UUID) (model.Task, error) {
	if m.task.ID != id {
		return model.Task{}, model.ErrNotFound
	}
	return m.task, nil
}

func (m *taskStoreMock) UpdateTask(_ context.Context, task model.Task) (model.Task, error) {
	m.task = task
	return task, nil
}

type projectStoreMock struct{}

func (projectStoreMock) GetProjectByID(_ context.Context, _ uuid.UUID) (model.Project, error) {
	return model.Project{}, nil
}

type agentRunStoreMock struct {
	run model.AgentRun
}

func (m *agentRunStoreMock) CreateAgentRun(_ context.Context, run model.AgentRun) (model.AgentRun, error) {
	m.run = run
	return run, nil
}

func (m *agentRunStoreMock) GetAgentRunByID(_ context.Context, id uuid.UUID) (model.AgentRun, error) {
	if m.run.ID != id {
		return model.AgentRun{}, model.ErrNotFound
	}
	return m.run, nil
}

func (m *agentRunStoreMock) UpdateAgentRun(_ context.Context, run model.AgentRun) (model.AgentRun, error) {
	m.run = run
	return run, nil
}

func mustUUID(value string) uuid.UUID {
	return uuid.MustParse(value)
}
