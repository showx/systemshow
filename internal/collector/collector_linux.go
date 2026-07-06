//go:build linux

package collector

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/showx/systemshow/internal/model"
)

// Collect 采集 systemd 服务列表。
func Collect(f Filter) (*model.Snapshot, error) {
	files, err := listUnitFiles()
	if err != nil {
		return nil, err
	}

	units, err := listUnits()
	if err != nil {
		return nil, err
	}

	now := model.Now()
	services := make([]model.Service, 0, len(files))

	for name, enableState := range files {
		u := units[name]
		svc := model.Service{
			Name:        name,
			LoadState:   u.Load,
			ActiveState: u.Active,
			SubState:    u.Sub,
			EnableState: enableState,
			Description: u.Description,
			CanEnable:   model.CanBeEnabled(enableState),
			BootEnabled: model.IsBootEnabled(enableState),
		}
		if Match(&svc, f) {
			services = append(services, svc)
		}
	}

	host, _ := os.Hostname()
	return &model.Snapshot{
		Services:    services,
		CollectedAt: now,
		Host:        host,
	}, nil
}

type unitRow struct {
	Load, Active, Sub, Description string
}

func listUnitFiles() (map[string]string, error) {
	out, err := exec.Command("systemctl", "list-unit-files",
		"--type=service", "--no-pager", "--no-legend").Output()
	if err != nil {
		return nil, fmt.Errorf("systemctl list-unit-files: %w", err)
	}

	result := make(map[string]string)
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		name := fields[0]
		state := fields[len(fields)-1]
		result[name] = state
	}
	return result, nil
}

func listUnits() (map[string]unitRow, error) {
	out, err := exec.Command("systemctl", "list-units",
		"--type=service", "--all", "--no-pager", "--no-legend").Output()
	if err != nil {
		return nil, fmt.Errorf("systemctl list-units: %w", err)
	}

	result := make(map[string]unitRow)
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		name := fields[0]
		result[name] = unitRow{
			Load:        fields[1],
			Active:      fields[2],
			Sub:         fields[3],
			Description: strings.Join(fields[4:], " "),
		}
	}
	return result, nil
}
