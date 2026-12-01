package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"ybub/models"
)

var composeCommands = map[string]string{
	"up": "docker compose up -d", "down": "docker compose down",
	"pull": "docker compose pull", "logs": "docker compose logs --no-color --tail=100",
}

func (s *SSHService) Compose(ctx context.Context, host models.Server, project models.Project, action string, log func(string)) (*models.Observation, error) {
	dir, inspect := project.Path, "docker compose ps --all --format json"
	if project.InspectOnly {
		if err := project.ValidateInspection(); err != nil {
			return nil, err
		}
		if action != "inspect" {
			return nil, errors.New("此项目仅支持巡检")
		}
		dir, inspect = "/", "docker compose --project-name "+project.Name+" ps --all --format json"
	} else if strings.TrimSpace(dir) == "" {
		return nil, errors.New("项目目录为空")
	}
	command, valid := composeCommands[action]
	if !valid && action != "inspect" {
		return nil, errors.New("未知 Compose 操作")
	}
	client, err := s.getSSHClient(ctx, host)
	if err != nil {
		return nil, err
	}
	defer client.Close()
	execute := func(command string, output func(string, bool)) error {
		return s.executeSession(client, command, dir, output)
	}
	if action != "inspect" {
		log("$ " + command)
		if err := execute(command, func(line string, _ bool) { log(line) }); err != nil {
			return nil, err
		}
		if action != "up" && action != "down" {
			return nil, nil
		}
	}
	observed := models.Observation{Containers: []models.ContainerState{}}
	var parseErr error
	err = execute(inspect, func(line string, stderr bool) {
		if stderr {
			log(line)
			return
		}
		if line == "" {
			return
		}
		var container models.ContainerState
		if parseErr != nil {
			return
		}
		if err := json.Unmarshal([]byte(line), &container); err != nil {
			parseErr = fmt.Errorf("无法解析 Compose 容器状态: %w", err)
			return
		}
		if container.Name == "" {
			parseErr = errors.New("Compose 容器状态缺少名称")
			return
		}
		observed.Containers = append(observed.Containers, container)
	})
	if err = errors.Join(err, parseErr); err != nil {
		return nil, fmt.Errorf("未能核实服务状态，请检查远端 docker compose 插件及项目目录: %w", err)
	}
	observed.CheckedAt = time.Now()
	log(fmt.Sprintf("已核实 %d 个容器", len(observed.Containers)))
	return &observed, nil
}
