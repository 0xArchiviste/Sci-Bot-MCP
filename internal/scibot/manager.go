package scibot

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
	"time"
)

const (
	defaultConversationTTL = 10 * time.Minute
)

type managedConversation struct {
	conversation *Conversation
	lastUsed     time.Time
}

type ConversationManager struct {
	client        *Client
	ttl           time.Duration
	mu            sync.RWMutex
	conversations map[string]*managedConversation
	stopGC        chan struct{}
}

func NewConversationManager(client *Client, ttl time.Duration) *ConversationManager {
	if ttl <= 0 {
		ttl = defaultConversationTTL
	}
	m := &ConversationManager{
		client:        client,
		ttl:           ttl,
		conversations: make(map[string]*managedConversation),
		stopGC:        make(chan struct{}),
	}
	go m.gcLoop()
	return m
}

func (m *ConversationManager) Open(ctx context.Context) (string, *Conversation, error) {
	conversation, err := DialConversation(ctx, m.client)
	if err != nil {
		return "", nil, err
	}

	id, err := randomConversationID()
	if err != nil {
		conversation.Close()
		return "", nil, err
	}

	m.mu.Lock()
	m.conversations[id] = &managedConversation{
		conversation: conversation,
		lastUsed:     time.Now(),
	}
	m.mu.Unlock()
	return id, conversation, nil
}

func (m *ConversationManager) Get(id string) (*Conversation, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	entry, ok := m.conversations[id]
	if !ok {
		return nil, fmt.Errorf("conversation %q not found", id)
	}
	entry.lastUsed = time.Now()
	return entry.conversation, nil
}

func (m *ConversationManager) CloseConversation(id string) error {
	m.mu.Lock()
	entry, ok := m.conversations[id]
	if ok {
		delete(m.conversations, id)
	}
	m.mu.Unlock()
	if !ok {
		return nil
	}
	return entry.conversation.Close()
}

func (m *ConversationManager) Shutdown() {
	close(m.stopGC)

	m.mu.Lock()
	conversations := make([]*Conversation, 0, len(m.conversations))
	for _, entry := range m.conversations {
		conversations = append(conversations, entry.conversation)
	}
	m.conversations = make(map[string]*managedConversation)
	m.mu.Unlock()

	for _, conversation := range conversations {
		conversation.Close()
	}
}

func (m *ConversationManager) gcLoop() {
	ticker := time.NewTicker(maxDuration(time.Minute, m.ttl/2))
	defer ticker.Stop()

	for {
		select {
		case <-m.stopGC:
			return
		case <-ticker.C:
			m.collectIdle()
		}
	}
}

func (m *ConversationManager) collectIdle() {
	now := time.Now()

	m.mu.Lock()
	toClose := make([]*Conversation, 0)
	for id, entry := range m.conversations {
		if now.Sub(entry.lastUsed) > m.ttl {
			delete(m.conversations, id)
			toClose = append(toClose, entry.conversation)
		}
	}
	m.mu.Unlock()

	for _, conversation := range toClose {
		conversation.Close()
	}
}

func randomConversationID() (string, error) {
	raw := make([]byte, 8)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("generate conversation id: %w", err)
	}
	return hex.EncodeToString(raw), nil
}

func maxDuration(a, b time.Duration) time.Duration {
	if a > b {
		return a
	}
	return b
}
