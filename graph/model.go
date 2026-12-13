// Package graph reasons about an explicitly bounded cloud capability model.
// It does not claim to emulate AWS IAM policy evaluation.
package graph

import "time"

type Node struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Label string `json:"label"`
}

type Edge struct {
	ID          string `json:"id"`
	From        string `json:"from"`
	To          string `json:"to"`
	Action      string `json:"action"`
	Effect      string `json:"effect"`
	Removable   bool   `json:"removable"`
	Cost        int    `json:"cost"`
	RequiresMFA bool   `json:"requires_mfa"`
	ExpiresAt   string `json:"expires_at,omitempty"`
}

type Request struct {
	Principal string `json:"principal"`
	Resource  string `json:"resource"`
	Action    string `json:"action"`
}

type Snapshot struct {
	Version   int       `json:"version"`
	Name      string    `json:"name"`
	Nodes     []Node    `json:"nodes"`
	Edges     []Edge    `json:"edges"`
	Forbidden []Request `json:"forbidden"`
	Required  []Request `json:"required"`
}

type Context struct {
	At  time.Time
	MFA bool
}
type Witness struct {
	Request   Request  `json:"request"`
	Reachable bool     `json:"reachable"`
	EdgeIDs   []string `json:"edge_ids"`
}
type Analysis struct {
	SnapshotSHA256 string    `json:"snapshot_sha256"`
	At             string    `json:"at"`
	MFA            bool      `json:"mfa"`
	Forbidden      []Witness `json:"forbidden"`
	Required       []Witness `json:"required"`
}
type Plan struct {
	Status  string   `json:"status"`
	Removed []string `json:"removed_edge_ids"`
	Cost    int      `json:"cost"`
	States  int      `json:"states_explored"`
	Before  Analysis `json:"before"`
	After   Analysis `json:"after"`
	Optimal bool     `json:"optimal_in_model"`
}
