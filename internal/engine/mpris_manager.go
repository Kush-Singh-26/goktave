package engine

import "github.com/Kush-Singh-26/goktave/internal/mpris"

// SetMPRIS registers the MPRIS manager used for media key integration.
func (e *DefaultEngine) SetMPRIS(m *mpris.Manager) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.mpris = m
}
