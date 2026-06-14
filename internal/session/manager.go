package session

import (
	"sync"
	"time"
)

type Manager struct {
	mu sync.RWMutex

	sessions map[string]*Session
}

func New() *Manager {
	return &Manager{
		sessions: make(
			map[string]*Session,
		),
	}
}

func (m *Manager) Register(
	imei string,
	remote string,
) {

	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()

	m.sessions[imei] = &Session{
		IMEI: imei,

		ConnectedAt: now,
		LastSeen:    now,

		RemoteAddr: remote,
	}
}

func (m *Manager) Touch(
	imei string,
) {

	m.mu.Lock()
	defer m.mu.Unlock()

	if s, ok :=
		m.sessions[imei]; ok {

		s.LastSeen = time.Now()
	}
}

func (m *Manager) Remove(
	imei string,
) {

	m.mu.Lock()
	defer m.mu.Unlock()

	delete(
		m.sessions,
		imei,
	)
}

func (m *Manager) Count() int {

	m.mu.RLock()
	defer m.mu.RUnlock()

	return len(
		m.sessions,
	)
}
