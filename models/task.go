package models

import "time"

type ContainerState struct {
	Image      string        `json:"image"`
	Publishers []PortBinding `json:"publishers"`
	Name       string        `json:"name"`
	Service    string        `json:"service"`
	State      string        `json:"state"`
	Health     string        `json:"health"`
}

type PortBinding struct {
	URL           string `json:"url"`
	TargetPort    int    `json:"targetPort"`
	PublishedPort int    `json:"publishedPort"`
	Protocol      string `json:"protocol"`
}

type Observation struct {
	CheckedAt  time.Time        `json:"checkedAt"`
	Containers []ContainerState `json:"containers"`
}

type Task struct {
	Recovery     *Recovery    `json:"recovery,omitempty"`
	OutputOffset int64        `json:"outputOffset,omitempty"`
	SnapshotID   string       `json:"snapshotId,omitempty"`
	Archived     bool         `json:"archived,omitempty"`
	ID           string       `json:"id"`
	ServerID     string       `json:"serverId"`
	ProjectID    string       `json:"projectId"`
	Target       string       `json:"target"`
	Kind         string       `json:"kind"`
	Title        string       `json:"title"`
	State        string       `json:"state"`
	Started      time.Time    `json:"started"`
	Finished     *time.Time   `json:"finished,omitempty"`
	Error        string       `json:"error"`
	Output       []string     `json:"output"`
	Revision     int64        `json:"revision"`
	Observation  *Observation `json:"observation,omitempty"`
}

type TaskChanges struct {
	JournalError string                 `json:"journalError,omitempty"`
	Observations map[string]Observation `json:"observations"`
	Revision     int64                  `json:"revision"`
	IDs          []string               `json:"ids"`
	Changed      []Task                 `json:"changed"`
}
