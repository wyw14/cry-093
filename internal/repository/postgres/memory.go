package postgres

import (
	"context"
	"fmt"
	"sync"

	"github.com/wyw14/cry-093/internal/domain/audit"
	"github.com/wyw14/cry-093/internal/domain/community"
	"github.com/wyw14/cry-093/internal/domain/invitations"
	"github.com/wyw14/cry-093/internal/domain/skills"
	"github.com/wyw14/cry-093/internal/domain/tasks"
)

type Memory struct {
	mu          sync.RWMutex
	Users       map[string]community.User
	Offers      map[string]skills.Offer
	Tasks       map[string]tasks.Task
	Invitations map[string]invitations.Invitation
	Audits      []audit.Event
}

func NewMemory() *Memory {
	return &Memory{Users: map[string]community.User{}, Offers: map[string]skills.Offer{}, Tasks: map[string]tasks.Task{}, Invitations: map[string]invitations.Invitation{}}
}
func (m *Memory) GetUser(ctx context.Context, id string) (community.User, error) {
	select {
	case <-ctx.Done():
		return community.User{}, ctx.Err()
	default:
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	v, ok := m.Users[id]
	if !ok {
		return v, fmt.Errorf("user %s not found", id)
	}
	return v, nil
}
func (m *Memory) PutUser(ctx context.Context, v community.User) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Users[v.ID] = v
	return nil
}
func (m *Memory) ListUsers(ctx context.Context, communityID string) ([]community.User, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := []community.User{}
	for _, u := range m.Users {
		if u.Community == communityID {
			out = append(out, u)
		}
	}
	return out, nil
}
func (m *Memory) GetOffer(ctx context.Context, id string) (skills.Offer, error) {
	if err := ctx.Err(); err != nil {
		return skills.Offer{}, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	v, ok := m.Offers[id]
	if !ok {
		return v, fmt.Errorf("offer %s not found", id)
	}
	return v, nil
}
func (m *Memory) PutOffer(ctx context.Context, v skills.Offer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Offers[v.ID] = v
	return nil
}
func (m *Memory) ListOffers(ctx context.Context, c string) ([]skills.Offer, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := []skills.Offer{}
	for _, o := range m.Offers {
		if u, ok := m.Users[o.OwnerID]; ok && u.Community == c {
			out = append(out, o)
		}
	}
	return out, nil
}
func (m *Memory) GetTask(ctx context.Context, id string) (tasks.Task, error) {
	if err := ctx.Err(); err != nil {
		return tasks.Task{}, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	v, ok := m.Tasks[id]
	if !ok {
		return v, fmt.Errorf("task %s not found", id)
	}
	return v, nil
}
func (m *Memory) PutTask(ctx context.Context, v tasks.Task) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Tasks[v.ID] = v
	return nil
}
func (m *Memory) ListOpen(ctx context.Context, skill string) ([]tasks.Task, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := []tasks.Task{}
	for _, t := range m.Tasks {
		if t.Skill == skill && t.Status == tasks.Open {
			out = append(out, t)
		}
	}
	return out, nil
}
func (m *Memory) GetInvitation(ctx context.Context, id string) (invitations.Invitation, error) {
	if err := ctx.Err(); err != nil {
		return invitations.Invitation{}, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	v, ok := m.Invitations[id]
	if !ok {
		return v, fmt.Errorf("invitation %s not found", id)
	}
	return v, nil
}
func (m *Memory) PutInvitation(ctx context.Context, v invitations.Invitation) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Invitations[v.ID] = v
	return nil
}
func (m *Memory) FindAccepted(ctx context.Context, provider, task string) ([]invitations.Invitation, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := []invitations.Invitation{}
	for _, v := range m.Invitations {
		if v.ProviderID == provider && v.TaskID == task && v.Status == invitations.Accepted {
			out = append(out, v)
		}
	}
	return out, nil
}
func (m *Memory) Append(ctx context.Context, e audit.Event) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Audits = append(m.Audits, e)
	return nil
}
func (m *Memory) Within(ctx context.Context, fn func(context.Context) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return fn(ctx)
}

var _ = (*Memory)(nil)
