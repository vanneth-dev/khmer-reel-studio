package deps

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// InstallJobSnapshot represents the live state of a background smart installation.
type InstallJobSnapshot struct {
	ID             string             `json:"id"`
	Status         string             `json:"status"` // "idle" | "running" | "done" | "error" | "cancelled"
	Mode           string             `json:"mode,omitempty"`
	CurrentDepID   string             `json:"currentDepId,omitempty"`
	CurrentDepName string             `json:"currentDepName,omitempty"`
	Detail         string             `json:"detail,omitempty"`
	StepIndex      int                `json:"stepIndex"`
	TotalSteps     int                `json:"totalSteps"`
	Percent        int                `json:"percent"`
	Results        []InstallDepResult `json:"results,omitempty"`
	Error          string             `json:"error,omitempty"`
	StartedAt      string             `json:"startedAt,omitempty"`
	FinishedAt     string             `json:"finishedAt,omitempty"`
}

// InstallManager runs dependency installations asynchronously in the background
// so HTTP requests return immediately and never hit client/proxy timeouts.
type InstallManager struct {
	mu      sync.Mutex
	job     InstallJobSnapshot
	cancel  context.CancelFunc
	running bool
}

// NewInstallManager creates a new smart background installer manager.
func NewInstallManager() *InstallManager {
	return &InstallManager{
		job: InstallJobSnapshot{Status: "idle"},
	}
}

// Status returns a safe copy of the current background installation state.
func (m *InstallManager) Status() InstallJobSnapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	snap := m.job
	if len(m.job.Results) > 0 {
		snap.Results = append([]InstallDepResult(nil), m.job.Results...)
	}
	return snap
}

// Cancel stops an active installation job if one is running.
func (m *InstallManager) Cancel() InstallJobSnapshot {
	m.mu.Lock()
	cancel := m.cancel
	if m.running {
		m.job.Status = "cancelled"
		m.job.Detail = "Installation cancelled by user."
		m.job.FinishedAt = time.Now().Format(time.RFC3339)
		m.running = false
		m.cancel = nil
	}
	snap := m.job
	m.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	return snap
}

// Start launches a smart background installation for the specified dependency IDs
// (or all missing required/recommended dependencies when ids is empty).
// If a job is already running, it returns the active job snapshot immediately.
func (m *InstallManager) Start(studioRoot, browserPath string, ids []string, includeRecommended bool) InstallJobSnapshot {
	m.mu.Lock()
	if m.running {
		snap := m.job
		if len(m.job.Results) > 0 {
			snap.Results = append([]InstallDepResult(nil), m.job.Results...)
		}
		m.mu.Unlock()
		return snap
	}

	current := CheckSkillDependencies(studioRoot, browserPath)
	byID := make(map[string]SkillDependencyStatus, len(current))
	for _, d := range current {
		byID[d.ID] = d
	}

	var queue []SkillDependencyStatus
	mode := "single"
	if len(ids) > 0 {
		for _, id := range ids {
			if st, ok := byID[id]; ok && !st.Ready {
				queue = append(queue, st)
			}
		}
	} else {
		mode = "required"
		order := []string{"ffmpeg", "python", "python_packages", "fonts", "browser"}
		if includeRecommended {
			mode = "all"
			order = append(order, "blender", "node")
		}
		for _, id := range order {
			if st, ok := byID[id]; ok && !st.Ready {
				queue = append(queue, st)
			}
		}
	}

	if len(queue) == 0 {
		m.job = InstallJobSnapshot{
			ID:         fmt.Sprintf("inst-%d", time.Now().UnixMilli()),
			Status:     "done",
			Mode:       mode,
			Detail:     "All selected tools are already installed and ready.",
			StepIndex:  0,
			TotalSteps: 0,
			Percent:    100,
			StartedAt:  time.Now().Format(time.RFC3339),
			FinishedAt: time.Now().Format(time.RFC3339),
		}
		snap := m.job
		m.mu.Unlock()
		return snap
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	m.cancel = cancel
	m.running = true
	m.job = InstallJobSnapshot{
		ID:             fmt.Sprintf("inst-%d", time.Now().UnixMilli()),
		Status:         "running",
		Mode:           mode,
		CurrentDepID:   queue[0].ID,
		CurrentDepName: queue[0].Name,
		Detail:         fmt.Sprintf("Preparing to install %s...", queue[0].Name),
		StepIndex:      1,
		TotalSteps:     len(queue),
		Percent:        5,
		Results:        make([]InstallDepResult, 0, len(queue)),
		StartedAt:      time.Now().Format(time.RFC3339),
	}
	snap := m.job
	m.mu.Unlock()

	go m.runQueue(ctx, studioRoot, queue)
	return snap
}

func (m *InstallManager) runQueue(ctx context.Context, studioRoot string, queue []SkillDependencyStatus) {
	defer func() {
		m.mu.Lock()
		if m.cancel != nil {
			m.cancel()
			m.cancel = nil
		}
		m.running = false
		m.mu.Unlock()
	}()

	total := len(queue)
	var failed []string

	for i, dep := range queue {
		if ctx.Err() != nil {
			m.mu.Lock()
			if m.job.Status == "running" {
				m.job.Status = "cancelled"
				m.job.Detail = "Installation cancelled."
				m.job.FinishedAt = time.Now().Format(time.RFC3339)
			}
			m.mu.Unlock()
			return
		}

		pct := int(float64(i) / float64(total) * 100)
		if pct < 8 {
			pct = 8
		}
		m.mu.Lock()
		m.job.CurrentDepID = dep.ID
		m.job.CurrentDepName = dep.Name
		m.job.StepIndex = i + 1
		m.job.TotalSteps = total
		m.job.Percent = pct
		m.job.Detail = fmt.Sprintf("Installing %s (%d/%d)...", dep.Name, i+1, total)
		m.mu.Unlock()

		res, err := InstallSkillDependency(ctx, studioRoot, dep.ID)

		// Smart verification: on Windows winget sometimes exits non-zero even after installing.
		if err != nil && verifyDepReadyAfterAttempt(studioRoot, dep.ID) {
			res.OK = true
			res.Error = ""
			res.Message = fmt.Sprintf("%s installed and verified.", dep.Name)
			err = nil
		}

		// Smart 1-time retry on transient failure (if not cancelled).
		if err != nil && ctx.Err() == nil {
			m.mu.Lock()
			m.job.Detail = fmt.Sprintf("Retrying %s (%d/%d)...", dep.Name, i+1, total)
			m.mu.Unlock()
			time.Sleep(2 * time.Second)
			res, err = InstallSkillDependency(ctx, studioRoot, dep.ID)
			if err != nil && verifyDepReadyAfterAttempt(studioRoot, dep.ID) {
				res.OK = true
				res.Error = ""
				res.Message = fmt.Sprintf("%s installed and verified.", dep.Name)
				err = nil
			}
		}

		if err != nil || !res.OK {
			failed = append(failed, fmt.Sprintf("%s (%s)", dep.Name, res.Error))
		}

		m.mu.Lock()
		m.job.Results = append(m.job.Results, res)
		m.job.Percent = int(float64(i+1) / float64(total) * 100)
		m.mu.Unlock()
	}

	m.mu.Lock()
	if m.job.Status == "running" {
		m.job.CurrentDepID = ""
		m.job.CurrentDepName = ""
		m.job.Percent = 100
		m.job.FinishedAt = time.Now().Format(time.RFC3339)
		if len(failed) > 0 {
			m.job.Status = "error"
			m.job.Error = fmt.Sprintf("Some items need attention: %s", joinStrings(failed, " · "))
			m.job.Detail = m.job.Error
		} else {
			m.job.Status = "done"
			m.job.Detail = "All selected studio requirements are installed and ready!"
		}
	}
	m.mu.Unlock()
}

func verifyDepReadyAfterAttempt(studioRoot, id string) bool {
	switch id {
	case "ffmpeg":
		return FindFFmpeg(studioRoot) != ""
	case "python":
		p, _ := FindPython()
		return p != ""
	case "python_packages":
		p, _ := FindPython()
		if p == "" {
			return false
		}
		ok, _ := checkPythonPackages(p)
		return ok
	case "fonts":
		ok, _ := checkKhmerFonts(studioRoot)
		return ok
	case "blender":
		p, _ := FindBlender()
		return p != ""
	case "node":
		p, _ := FindNode()
		return p != ""
	default:
		return false
	}
}

func joinStrings(items []string, sep string) string {
	out := ""
	for i, s := range items {
		if i > 0 {
			out += sep
		}
		out += s
	}
	return out
}
