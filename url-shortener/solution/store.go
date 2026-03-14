package main

import (
	"errors"
	"math/rand"
	"sync"
	"time"
)

var ErrNotFound = errors.New("link not found")

type Link struct {
	Code        string    `json:"code"`
	OriginalURL string    `json:"original_url"`
	ShortURL    string    `json:"short_url"`
	Clicks      int       `json:"clicks"`
	CreatedAt   time.Time `json:"created_at"`
}

type Store struct {
	mu    sync.RWMutex
	links map[string]Link
}

func NewStore() *Store {
	return &Store{links: make(map[string]Link)}
}

func (s *Store) Save(originalURL, baseURL string) Link {
	code := generateCode(6)
	link := Link{
		Code:        code,
		OriginalURL: originalURL,
		ShortURL:    baseURL + "/r/" + code,
		CreatedAt:   time.Now(),
	}
	s.mu.Lock()
	s.links[code] = link
	s.mu.Unlock()
	return link
}

func (s *Store) Get(code string) (Link, error) {
	s.mu.RLock()
	l, ok := s.links[code]
	s.mu.RUnlock()
	if !ok {
		return Link{}, ErrNotFound
	}
	return l, nil
}

func (s *Store) IncrClick(code string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if l, ok := s.links[code]; ok {
		l.Clicks++
		s.links[code] = l
	}
}

func (s *Store) List() []Link {
	s.mu.RLock()
	defer s.mu.RUnlock()
	links := make([]Link, 0, len(s.links))
	for _, l := range s.links {
		links = append(links, l)
	}
	return links
}

func (s *Store) Delete(code string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.links[code]; !ok {
		return ErrNotFound
	}
	delete(s.links, code)
	return nil
}

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func generateCode(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}
