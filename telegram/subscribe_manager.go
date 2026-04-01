package telegram

import "sync"

const (
	LevelError = "ERROR"
	LevelInfo  = "INFO"
	LevelDebug = "DEBUG"
)

type Subscribers struct {
	mux          sync.RWMutex
	chats        map[int64]struct{}
	levels       map[int64]string
	defaultLevel string
}

func NewSubscribers() *Subscribers {
	defaultLevel := LevelError

	return &Subscribers{
		chats:        make(map[int64]struct{}),
		levels:       make(map[int64]string),
		defaultLevel: defaultLevel,
	}
}

func (s *Subscribers) Add(id int64) {
	s.mux.Lock()
	defer s.mux.Unlock()
	s.chats[id] = struct{}{}
	if _, exists := s.levels[id]; !exists {
		s.levels[id] = s.defaultLevel
	}
}

func (s *Subscribers) Remove(id int64) {
	s.mux.Lock()
	defer s.mux.Unlock()
	delete(s.chats, id)
}

func (s *Subscribers) SetLevel(id int64, level string) {
	s.mux.Lock()
	defer s.mux.Unlock()
	s.levels[id] = level
}

func (s *Subscribers) GetLevel(id int64) string {
	s.mux.RLock()
	defer s.mux.RUnlock()

	level, ok := s.levels[id]
	if !ok {
		return s.defaultLevel
	}
	return level
}

func (s *Subscribers) List() []int64 {
	s.mux.RLock()
	defer s.mux.RUnlock()

	result := make([]int64, 0, len(s.chats))
	for id := range s.chats {
		result = append(result, id)
	}
	return result
}

func (s *Subscribers) Exists(id int64) bool {
	s.mux.RLock()
	defer s.mux.RUnlock()
	_, ok := s.chats[id]
	return ok
}

func (s *Subscribers) Count() int {
	s.mux.RLock()
	defer s.mux.RUnlock()
	return len(s.chats)
}
