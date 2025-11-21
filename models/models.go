package models

type Stats struct {
	CPU      float64                `json:"cpu"`
	RAM      float64                `json:"ram"`
	Disk     float64                `json:"disk"`
	Uptime   uint64                 `json:"uptime"`
	Services []ServiceStats         `json:"services"`
	Docker   []DockerContainerStats `json:"docker"`
	Error    string                 `json:"error,omitempty"`
}

type Host struct {
	Hostname string `json:"hostname"`
	Stats    Stats  `json:"stats"`
}

type ServiceStats struct {
	Name   string  `json:"name"`
	Status string  `json:"status"`
	Pid    int     `json:"pid"`
	CPU    float64 `json:"cpu"`    //%
	Memory uint64  `json:"memory"` //bytes
}

type DockerContainerStats struct {
	Name   string  `json:"name"`
	ID     string  `json:"id"`
	Status string  `json:"status"`
	CPU    float64 `json:"cpu"`
	Memory uint64  `json:"memory"`
}
