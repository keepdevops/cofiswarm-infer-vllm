// Package bus wires the vllm inference engine onto the NATS observer bus via the shared
// cofiswarm-observer-sdk service component: it announces presence and serves the engine's
// .infer.vllm.* capability subjects (the bus equivalents of its HTTP /healthz and /v1/info).
//
// Contract (shared with infer-mlx): .health is process liveness, so a briefly-down engine
// server does not flap the component offline; .info carries the engine server URL and a real
// Available check, which is where engine state is reported.
package bus

import (
	"log"

	"github.com/keepdevops/cofiswarm-infer-vllm/internal/engine"
	"github.com/keepdevops/cofiswarm-observer-sdk/pkg/servicecomponent"
)

// Capability subjects (must match observer's bus/subjects.py).
const (
	SubjInfo   = servicecomponent.Prefix + ".infer.vllm.info"
	SubjHealth = servicecomponent.Prefix + ".infer.vllm.health"
)

// Routes wires the engine's capability subjects. Reply field names carry schema_version for
// the major-version gate, mirroring the resource components (kvpool/slot-manager/launcher).
func Routes(engineName string) map[string]servicecomponent.Handler {
	return map[string]servicecomponent.Handler{
		SubjInfo:   func([]byte) (any, error) { return Info(engineName), nil },
		SubjHealth: healthHandler(),
	}
}

// Info reports the engine, the server this sidecar fronts, and whether that server is serving
// right now. Also served as HTTP /v1/info.
func Info(engineName string) InfoReply {
	url := engine.ServerURL()
	r := InfoReply{
		SchemaVersion: servicecomponent.SchemaVersion, OK: true,
		Engine: engineName, Server: url, Available: true,
	}
	if err := engine.Check(url); err != nil {
		log.Printf("infer-vllm: engine server %s unavailable: %v", url, err)
		r.Available, r.Error = false, err.Error()
	}
	return r
}

// healthHandler returns process liveness by contract (see package doc).
func healthHandler() servicecomponent.Handler {
	return func([]byte) (any, error) {
		return healthReply{SchemaVersion: servicecomponent.SchemaVersion, OK: true, Status: "ok"}, nil
	}
}

// InfoReply is the .infer.vllm.info and /v1/info body.
type InfoReply struct {
	SchemaVersion string `json:"schema_version"`
	OK            bool   `json:"ok"`
	Error         string `json:"error,omitempty"`
	Engine        string `json:"engine"`
	Server        string `json:"server"`
	Available     bool   `json:"available"`
}

type healthReply struct {
	SchemaVersion string `json:"schema_version"`
	OK            bool   `json:"ok"`
	Error         string `json:"error,omitempty"`
	Status        string `json:"status"`
}
