package domain

import "time"

type Tool string

const (
	ToolDevin   Tool = "devin"
	ToolCopilot Tool = "copilot"
	ToolBedrock Tool = "bedrock"
)

type Event struct {
	ID          string
	DeveloperID string
	Tool        Tool
	Quantity    float64
	CostMicros  int64 // 1 dólar = 1.000.000
	Timestamp   time.Time
}
