package application

import (
	"context"
	"fmt"
	"time"

	"github.com/wyw14/cry-093/internal/domain/audit"
	"github.com/wyw14/cry-093/internal/domain/community"
	"github.com/wyw14/cry-093/internal/domain/invitations"
	"github.com/wyw14/cry-093/internal/domain/matching"
	"github.com/wyw14/cry-093/internal/domain/shared"
	"github.com/wyw14/cry-093/internal/domain/skills"
	"github.com/wyw14/cry-093/internal/domain/tasks"
)

type Service struct {
	Users       UserRepository
	Offers      OfferRepository
	Tasks       TaskRepository
	Invitations InvitationRepository
	Audit       AuditSink
	Tx          Tx
	Clock       Clock
	IDs         IDGenerator
	Notify      Notifier
}

func (s Service) PublishOffer(ctx context.Context, owner, skill, description string, radius int, slots []skills.Slot) (skills.Offer, error) {
	now := s.Clock.Now()
	offer, err := skills.NewOffer(s.IDs.New(), owner, skill, description, radius, slots, now)
	if err != nil {
		return skills.Offer{}, err
	}
	if err = s.Offers.PutOffer(ctx, offer); err != nil {
		return skills.Offer{}, err
	}
	s.appendAudit(ctx, owner, "offer", offer.ID, "publish", nil, map[string]string{"status": string(offer.Status)})
	return offer, nil
}

func (s Service) CreateTask(ctx context.Context, requester, skill, description, address string, start time.Time, duration, distance, urgency int) (tasks.Task, error) {
	task, err := tasks.NewTask(s.IDs.New(), requester, skill, description, address, start, duration, distance, urgency, s.Clock.Now())
	if err != nil {
		return tasks.Task{}, err
	}
	if err = s.Tasks.PutTask(ctx, task); err != nil {
		return tasks.Task{}, err
	}
	s.appendAudit(ctx, requester, "task", task.ID, "create", nil, map[string]string{"status": string(task.Status)})
	return task, nil
}

func (s Service) Match(ctx context.Context, taskID string) ([]matching.Candidate, error) {
	task, err := s.Tasks.GetTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	requester, err := s.Users.GetUser(ctx, task.RequesterID)
	if err != nil {
		return nil, err
	}
	offers, err := s.Offers.ListOffers(ctx, requester.Community)
	if err != nil {
		return nil, err
	}
	users, err := s.Users.ListUsers(ctx, requester.Community)
	if err != nil {
		return nil, err
	}
	byID := candidateDirectory(users, requester)
	return matching.Matcher{}.Rank(task, requester, offers, byID), nil
}

func candidateDirectory(users []community.User, requester community.User) map[string]community.User {
	byID := make(map[string]community.User, len(users)+1)
	for _, user := range users {
		byID[user.ID] = user
	}
	if requester.Active {
		byID[requester.ID] = requester
	}
	return byID
}

func (s Service) Invite(ctx context.Context, taskID, providerID, offerID string, minutes int, ttl time.Duration) (invitations.Invitation, error) {
	task, err := s.Tasks.GetTask(ctx, taskID)
	if err != nil {
		return invitations.Invitation{}, err
	}
	if task.RequesterID == providerID {
		return invitations.Invitation{}, shared.Err(shared.InvalidInput, "requester cannot invite self")
	}
	inv, err := invitations.New(s.IDs.New(), task.ID, task.RequesterID, providerID, minutes, s.Clock.Now().Add(ttl), s.Clock.Now())
	if err != nil {
		return invitations.Invitation{}, err
	}
	if err = task.Invite(providerID, offerID); err != nil {
		return invitations.Invitation{}, err
	}
	if err = s.Tasks.PutTask(ctx, task); err != nil {
		return invitations.Invitation{}, err
	}
	if err = s.Invitations.PutInvitation(ctx, inv); err != nil {
		return invitations.Invitation{}, err
	}
	s.appendAudit(ctx, task.RequesterID, "invitation", inv.ID, "create", nil, map[string]string{"status": string(inv.Status)})
	return inv, nil
}

func (s Service) Accept(ctx context.Context, invitationID string) error {
	inv, err := s.Invitations.GetInvitation(ctx, invitationID)
	if err != nil {
		return err
	}
	if err = inv.Accept(s.Clock.Now()); err != nil {
		return err
	}
	task, err := s.Tasks.GetTask(ctx, inv.TaskID)
	if err != nil {
		return err
	}
	if err = task.Schedule(); err != nil {
		return err
	}
	if err = s.Invitations.PutInvitation(ctx, inv); err != nil {
		return err
	}
	if err = s.Tasks.PutTask(ctx, task); err != nil {
		return err
	}
	s.appendAudit(ctx, inv.ProviderID, "invitation", inv.ID, "accept", map[string]string{"status": "pending"}, map[string]string{"status": string(inv.Status)})
	if s.Notify != nil {
		_ = s.Notify.Notify(ctx, inv.RequesterID, fmt.Sprintf("task %s scheduled", task.ID))
	}
	return nil
}

func (s Service) CancelTask(ctx context.Context, taskID, actor string) error {
	task, err := s.Tasks.GetTask(ctx, taskID)
	if err != nil {
		return err
	}
	if task.RequesterID != actor {
		return shared.Err(shared.Forbidden, "only requester can cancel")
	}
	before := map[string]string{"status": string(task.Status)}
	if err = task.Cancel(); err != nil {
		return err
	}
	if err = s.Tasks.PutTask(ctx, task); err != nil {
		return err
	}
	s.appendAudit(ctx, actor, "task", task.ID, "cancel", before, map[string]string{"status": string(task.Status)})
	return nil
}

func (s Service) appendAudit(ctx context.Context, actor, entity, entityID, reason string, before, after map[string]string) {
	if s.Audit != nil {
		_ = s.Audit.Append(ctx, audit.New(s.IDs.New(), actor, "application", entity, entityID, reason, before, after, s.Clock.Now()))
	}
}
