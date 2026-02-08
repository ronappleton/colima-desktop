package app

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/creack/pty"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type EngineService struct {
	mu       sync.RWMutex
	selected string
	settings *SettingsService

	execMu       sync.RWMutex
	execSessions map[string]*execSession
	execSeq      uint64
}

type execSession struct {
	id       string
	cmd      *exec.Cmd
	ptyFile  *os.File
	shutdown chan struct{}
}

func NewEngineService(settings *SettingsService) *EngineService {
	svc := &EngineService{
		settings:     settings,
		execSessions: make(map[string]*execSession),
	}
	if settings != nil {
		if s, err := settings.Get(context.Background()); err == nil {
			svc.selected = s.PreferredEngine
		}
	}
	return svc
}

func (s *EngineService) ListEngines(ctx context.Context) ([]EngineInfo, error) {
	engines := []EngineInfo{}

	ctxOut, ctxErr := runCommand(ctx, "docker", "context", "ls", "--format", "{{.Name}}\t{{.Current}}\t{{.Description}}")
	if ctxErr == nil {
		for _, line := range strings.Split(ctxOut, "\n") {
			if strings.TrimSpace(line) == "" {
				continue
			}
			parts := strings.SplitN(line, "\t", 3)
			name := parts[0]
			active := len(parts) > 1 && strings.TrimSpace(parts[1]) == "*"
			desc := ""
			if len(parts) > 2 {
				desc = parts[2]
			}
			kind := EngineDocker
			if name == "colima" {
				kind = EngineColima
			}
			engines = append(engines, EngineInfo{
				ID:          name,
				Kind:        kind,
				Active:      active,
				Available:   true,
				Description: desc,
			})
		}
	}

	colimaStatus, colimaErr := runCommand(ctx, "colima", "status")
	if colimaErr == nil {
		for i := range engines {
			if engines[i].ID == "colima" {
				engines[i].Description = strings.TrimSpace(colimaStatus)
			}
		}
	}

	return engines, nil
}

func (s *EngineService) GetSelectedEngine(ctx context.Context) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.selected != "" {
		return s.selected, nil
	}
	if s.settings != nil {
		if settings, err := s.settings.Get(ctx); err == nil {
			return settings.PreferredEngine, nil
		}
	}
	return "", nil
}

func (s *EngineService) SelectEngine(ctx context.Context, id string) error {
	s.mu.Lock()
	s.selected = id
	s.mu.Unlock()

	if s.settings != nil {
		return s.settings.UpdatePreferredEngine(id)
	}
	return nil
}

func (s *EngineService) ListContainers(ctx context.Context) ([]ContainerInfo, error) {
	args := []string{"ps", "--all", "--format", "{{.ID}}\t{{.Names}}\t{{.Image}}\t{{.Status}}\t{{.Ports}}\t{{.CreatedAt}}"}
	out, err := runCommand(ctx, "docker", s.withContext(ctx, args)...)
	if err != nil {
		return nil, err
	}

	containers := []ContainerInfo{}
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 6)
		info := ContainerInfo{}
		if len(parts) > 0 {
			info.ID = parts[0]
		}
		if len(parts) > 1 {
			info.Name = parts[1]
		}
		if len(parts) > 2 {
			info.Image = parts[2]
		}
		if len(parts) > 3 {
			info.Status = parts[3]
		}
		if len(parts) > 4 {
			info.Ports = parts[4]
		}
		if len(parts) > 5 {
			info.Created = parts[5]
		}
		containers = append(containers, info)
	}

	return containers, nil
}

func (s *EngineService) ContainerStats(ctx context.Context) ([]ContainerStat, error) {
	args := []string{"stats", "--no-stream", "--format", "{{.ID}}\t{{.CPUPerc}}\t{{.MemUsage}}\t{{.MemPerc}}"}
	out, err := runCommand(ctx, "docker", s.withContext(ctx, args)...)
	if err != nil {
		return nil, err
	}

	stats := []ContainerStat{}
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 4)
		info := ContainerStat{}
		if len(parts) > 0 {
			info.ID = parts[0]
		}
		if len(parts) > 1 {
			info.CPU = parts[1]
		}
		if len(parts) > 2 {
			info.Mem = parts[2]
		}
		if len(parts) > 3 {
			info.MemPerc = parts[3]
		}
		stats = append(stats, info)
	}

	return stats, nil
}

func (s *EngineService) ListImages(ctx context.Context) ([]ImageInfo, error) {
	args := []string{"images", "--format", "{{.ID}}\t{{.Repository}}\t{{.Tag}}\t{{.Size}}\t{{.CreatedSince}}"}
	out, err := runCommand(ctx, "docker", s.withContext(ctx, args)...)
	if err != nil {
		return nil, err
	}

	images := []ImageInfo{}
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 5)
		info := ImageInfo{}
		if len(parts) > 0 {
			info.ID = parts[0]
		}
		if len(parts) > 1 {
			info.Repository = parts[1]
		}
		if len(parts) > 2 {
			info.Tag = parts[2]
		}
		if len(parts) > 3 {
			info.Size = parts[3]
		}
		if len(parts) > 4 {
			info.CreatedSince = parts[4]
		}
		images = append(images, info)
	}

	return images, nil
}

func (s *EngineService) ListVolumes(ctx context.Context) ([]VolumeInfo, error) {
	args := []string{"volume", "ls", "--format", "{{.Name}}\t{{.Driver}}"}
	out, err := runCommand(ctx, "docker", s.withContext(ctx, args)...)
	if err != nil {
		return nil, err
	}

	volumes := []VolumeInfo{}
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		name := parts[0]
		driver := ""
		if len(parts) > 1 {
			driver = parts[1]
		}
		info := VolumeInfo{Name: name, Driver: driver}

		inspectOut, inspectErr := runCommand(ctx, "docker", s.withContext(ctx, []string{"volume", "inspect", name, "--format", "{{.Mountpoint}}\t{{.CreatedAt}}"})...)
		if inspectErr == nil {
			inspectParts := strings.SplitN(inspectOut, "\t", 2)
			if len(inspectParts) > 0 {
				info.Mountpoint = inspectParts[0]
			}
			if len(inspectParts) > 1 {
				info.CreatedAt = inspectParts[1]
			}
		}

		volumes = append(volumes, info)
	}

	return volumes, nil
}

func (s *EngineService) ContainerLogs(ctx context.Context, containerID string, tail int) (string, error) {
	args := []string{"logs"}
	if tail > 0 {
		args = append(args, "--tail", fmt.Sprintf("%d", tail))
	}
	args = append(args, containerID)

	return runCommand(ctx, "docker", s.withContext(ctx, args)...)
}

func (s *EngineService) ContainerEnv(ctx context.Context, containerID string) ([]EnvVar, error) {
	args := []string{"inspect", "--format", "{{range .Config.Env}}{{println .}}{{end}}", containerID}
	out, err := runCommand(ctx, "docker", s.withContext(ctx, args)...)
	if err != nil {
		return nil, err
	}

	vars := []EnvVar{}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			vars = append(vars, EnvVar{Key: parts[0], Value: parts[1]})
		} else {
			vars = append(vars, EnvVar{Key: line, Value: ""})
		}
	}

	return vars, nil
}

func (s *EngineService) ContainerInspect(ctx context.Context, containerID string) (string, error) {
	if strings.TrimSpace(containerID) == "" {
		return "", fmt.Errorf("container ID is required")
	}
	return runCommand(ctx, "docker", s.withContext(ctx, []string{"inspect", containerID})...)
}

func (s *EngineService) ExecInContainer(ctx context.Context, containerID string, command string) (string, error) {
	command = strings.TrimSpace(command)
	if command == "" {
		return "", fmt.Errorf("command is required")
	}

	parts := strings.Fields(command)
	args := append([]string{"exec", containerID}, parts...)

	return runCommand(ctx, "docker", s.withContext(ctx, args)...)
}

func (s *EngineService) StartExecSession(ctx context.Context, containerID string, shell string) (string, error) {
	shell = strings.TrimSpace(shell)
	if shell == "" {
		shell = "sh"
	}
	if containerID == "" {
		return "", fmt.Errorf("container ID is required")
	}

	shellParts := strings.Fields(shell)
	args := []string{"exec", "-it", containerID}
	args = append(args, shellParts...)

	cmd := exec.CommandContext(ctx, "docker", s.withContext(ctx, args)...)
	ptyFile, err := pty.Start(cmd)
	if err != nil {
		return "", err
	}

	sessionID := fmt.Sprintf("exec-%d", atomic.AddUint64(&s.execSeq, 1))
	session := &execSession{
		id:       sessionID,
		cmd:      cmd,
		ptyFile:  ptyFile,
		shutdown: make(chan struct{}),
	}

	s.execMu.Lock()
	s.execSessions[sessionID] = session
	s.execMu.Unlock()

	go s.streamExecOutput(session)
	go s.waitExec(session)

	return sessionID, nil
}

func (s *EngineService) WriteExecSession(ctx context.Context, sessionID string, data string) error {
	session := s.getExecSession(sessionID)
	if session == nil {
		return fmt.Errorf("exec session not found")
	}
	_, err := session.ptyFile.Write([]byte(data))
	return err
}

func (s *EngineService) ResizeExecSession(ctx context.Context, sessionID string, cols int, rows int) error {
	session := s.getExecSession(sessionID)
	if session == nil {
		return fmt.Errorf("exec session not found")
	}
	if cols < 1 || rows < 1 {
		return nil
	}
	return pty.Setsize(session.ptyFile, &pty.Winsize{Cols: uint16(cols), Rows: uint16(rows)})
}

func (s *EngineService) CloseExecSession(ctx context.Context, sessionID string) error {
	session := s.getExecSession(sessionID)
	if session == nil {
		return nil
	}
	s.removeExecSession(sessionID)
	close(session.shutdown)
	_ = session.ptyFile.Close()
	if session.cmd.Process != nil {
		_ = session.cmd.Process.Kill()
	}
	return nil
}

func (s *EngineService) StartContainer(ctx context.Context, containerID string) (string, error) {
	return runCommand(ctx, "docker", s.withContext(ctx, []string{"start", containerID})...)
}

func (s *EngineService) StopContainer(ctx context.Context, containerID string) (string, error) {
	return runCommand(ctx, "docker", s.withContext(ctx, []string{"stop", containerID})...)
}

func (s *EngineService) RestartContainer(ctx context.Context, containerID string) (string, error) {
	return runCommand(ctx, "docker", s.withContext(ctx, []string{"restart", containerID})...)
}

func (s *EngineService) RemoveContainer(ctx context.Context, containerID string, force bool, removeVolumes bool) (string, error) {
	args := []string{"rm"}
	if force {
		args = append(args, "-f")
	}
	if removeVolumes {
		args = append(args, "-v")
	}
	args = append(args, containerID)

	return runCommand(ctx, "docker", s.withContext(ctx, args)...)
}

func (s *EngineService) RemoveImage(ctx context.Context, imageID string, force bool) (string, error) {
	args := []string{"rmi"}
	if force {
		args = append(args, "-f")
	}
	args = append(args, imageID)

	return runCommand(ctx, "docker", s.withContext(ctx, args)...)
}

func (s *EngineService) PruneImages(ctx context.Context) (string, error) {
	return runCommand(ctx, "docker", s.withContext(ctx, []string{"image", "prune", "-f"})...)
}

func (s *EngineService) RemoveVolume(ctx context.Context, volumeName string) (string, error) {
	return runCommand(ctx, "docker", s.withContext(ctx, []string{"volume", "rm", volumeName})...)
}

func (s *EngineService) PruneVolumes(ctx context.Context) (string, error) {
	return runCommand(ctx, "docker", s.withContext(ctx, []string{"volume", "prune", "-f"})...)
}

func (s *EngineService) PruneContainers(ctx context.Context) (string, error) {
	return runCommand(ctx, "docker", s.withContext(ctx, []string{"container", "prune", "-f"})...)
}

func (s *EngineService) withContext(ctx context.Context, args []string) []string {
	selected, _ := s.GetSelectedEngine(ctx)
	if selected == "" {
		return args
	}
	return append([]string{"--context", selected}, args...)
}

func (s *EngineService) streamExecOutput(session *execSession) {
	buf := make([]byte, 4096)
	for {
		n, err := session.ptyFile.Read(buf)
		if n > 0 {
			application.Get().Event.Emit("exec:output", map[string]any{
				"id":   session.id,
				"data": string(buf[:n]),
			})
		}
		if err != nil {
			if err != io.EOF {
				application.Get().Event.Emit("exec:output", map[string]any{
					"id":   session.id,
					"data": fmt.Sprintf("\n[error] %v\n", err),
				})
			}
			return
		}
		select {
		case <-session.shutdown:
			return
		default:
		}
	}
}

func (s *EngineService) waitExec(session *execSession) {
	_ = session.cmd.Wait()
	_ = session.ptyFile.Close()
	application.Get().Event.Emit("exec:closed", map[string]any{
		"id": session.id,
	})
	s.removeExecSession(session.id)
}

func (s *EngineService) getExecSession(id string) *execSession {
	s.execMu.RLock()
	defer s.execMu.RUnlock()
	return s.execSessions[id]
}

func (s *EngineService) removeExecSession(id string) {
	s.execMu.Lock()
	delete(s.execSessions, id)
	s.execMu.Unlock()
}
