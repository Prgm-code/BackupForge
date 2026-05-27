package dockerexec

import (
	"context"
	"fmt"
	"log"
	"time"

	container "github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
)

type StartRunnerRequest struct {
	JobID            string
	Image            string
	Env              map[string]string
	Network          string
	Timeout          time.Duration
	MemoryBytes      int64
	NanoCPUs         int64
	KeepOnFailure    bool
	AllowHostGateway bool
}

type StartRunnerResult struct {
	ContainerID string
}

type ContainerState struct {
	ID      string
	Running bool
	Status  string
}

type Executor interface {
	StartRunner(ctx context.Context, req StartRunnerRequest) (*StartRunnerResult, error)
	StopContainer(ctx context.Context, containerID string, timeout time.Duration) error
	RemoveContainer(ctx context.Context, containerID string) error
	InspectContainer(ctx context.Context, containerID string) (*ContainerState, error)
}

type DockerExecutor struct {
	cli *client.Client
}

func NewDockerExecutor() (*DockerExecutor, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := cli.Ping(ctx); err != nil {
		_ = cli.Close()
		return nil, err
	}
	return &DockerExecutor{cli: cli}, nil
}

func (e *DockerExecutor) StartRunner(ctx context.Context, req StartRunnerRequest) (*StartRunnerResult, error) {
	operationCtx := ctx
	cancel := func() {}
	if req.Timeout > 0 {
		operationCtx, cancel = context.WithTimeout(ctx, req.Timeout)
	}
	defer cancel()

	env := make([]string, 0, len(req.Env))
	for k, v := range req.Env {
		env = append(env, k+"="+v)
	}
	name := "convex-backup-runner-" + req.JobID
	extraHosts := []string(nil)
	if req.AllowHostGateway {
		extraHosts = []string{"host.docker.internal:host-gateway"}
	}
	networkMode := container.NetworkMode(req.Network)
	log.Printf("[docker]\n  action  : runner.create\n  job     : %s\n  name    : %s\n  image   : %s\n  memory  : %d\n  cpus    : %d\n  timeout : %s", req.JobID, name, req.Image, req.MemoryBytes, req.NanoCPUs, req.Timeout)
	resp, err := e.cli.ContainerCreate(operationCtx, &container.Config{
		Image: req.Image,
		Env:   env,
		Labels: map[string]string{
			"backupforge.component": "runner",
			"backupforge.job_id":    req.JobID,
		},
	}, &container.HostConfig{
		Privileged:  false,
		ExtraHosts:  extraHosts,
		NetworkMode: networkMode,
		Resources: container.Resources{
			Memory:   req.MemoryBytes,
			NanoCPUs: req.NanoCPUs,
		},
	}, nil, nil, name)
	if err != nil {
		log.Printf("[docker]\n  action  : runner.create.error\n  job     : %s\n  name    : %s\n  image   : %s\n  error   : %v", req.JobID, name, req.Image, err)
		return nil, fmt.Errorf("create runner container: %w", err)
	}
	log.Printf("[docker]\n  action  : runner.created\n  job     : %s\n  name    : %s\n  id      : %s", req.JobID, name, resp.ID)
	if err := e.cli.ContainerStart(operationCtx, resp.ID, container.StartOptions{}); err != nil {
		log.Printf("[docker]\n  action  : runner.start.error\n  job     : %s\n  id      : %s\n  error   : %v", req.JobID, resp.ID, err)
		return nil, fmt.Errorf("start runner container: %w", err)
	}
	log.Printf("[docker]\n  action  : runner.started\n  job     : %s\n  id      : %s", req.JobID, resp.ID)
	return &StartRunnerResult{ContainerID: resp.ID}, nil
}

func (e *DockerExecutor) StopContainer(ctx context.Context, containerID string, timeout time.Duration) error {
	seconds := int(timeout.Seconds())
	return e.cli.ContainerStop(ctx, containerID, container.StopOptions{Timeout: &seconds})
}

func (e *DockerExecutor) RemoveContainer(ctx context.Context, containerID string) error {
	return e.cli.ContainerRemove(ctx, containerID, container.RemoveOptions{Force: true})
}

func (e *DockerExecutor) InspectContainer(ctx context.Context, containerID string) (*ContainerState, error) {
	info, err := e.cli.ContainerInspect(ctx, containerID)
	if err != nil {
		return nil, err
	}
	return &ContainerState{ID: info.ID, Running: info.State.Running, Status: info.State.Status}, nil
}

type MockExecutor struct {
	Started []StartRunnerRequest
}

func (m *MockExecutor) StartRunner(ctx context.Context, req StartRunnerRequest) (*StartRunnerResult, error) {
	m.Started = append(m.Started, req)
	log.Printf("[docker]\n  action  : runner.mock_started\n  job     : %s\n  image   : %s", req.JobID, req.Image)
	return &StartRunnerResult{ContainerID: "mock-" + req.JobID}, nil
}
func (m *MockExecutor) StopContainer(ctx context.Context, containerID string, timeout time.Duration) error {
	return nil
}
func (m *MockExecutor) RemoveContainer(ctx context.Context, containerID string) error { return nil }
func (m *MockExecutor) InspectContainer(ctx context.Context, containerID string) (*ContainerState, error) {
	return &ContainerState{ID: containerID, Running: false, Status: "exited"}, nil
}
