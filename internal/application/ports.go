package application

import (
	"context"
	"github.com/wyw14/cry-093/internal/domain/audit"
	"github.com/wyw14/cry-093/internal/domain/community"
	"github.com/wyw14/cry-093/internal/domain/invitations"
	"github.com/wyw14/cry-093/internal/domain/skills"
	"github.com/wyw14/cry-093/internal/domain/tasks"
	"time"
)

type Clock interface{ Now() time.Time }
type IDGenerator interface{ New() string }
type UserRepository interface {
	GetUser(context.Context, string) (community.User, error)
	PutUser(context.Context, community.User) error
	ListUsers(context.Context, string) ([]community.User, error)
}
type OfferRepository interface {
	GetOffer(context.Context, string) (skills.Offer, error)
	PutOffer(context.Context, skills.Offer) error
	ListOffers(context.Context, string) ([]skills.Offer, error)
}
type TaskRepository interface {
	GetTask(context.Context, string) (tasks.Task, error)
	PutTask(context.Context, tasks.Task) error
	ListOpen(context.Context, string) ([]tasks.Task, error)
}
type InvitationRepository interface {
	GetInvitation(context.Context, string) (invitations.Invitation, error)
	PutInvitation(context.Context, invitations.Invitation) error
	FindAccepted(context.Context, string, string) ([]invitations.Invitation, error)
}
type AuditSink interface {
	Append(context.Context, audit.Event) error
}
type Tx interface {
	Within(context.Context, func(context.Context) error) error
}
type Notifier interface {
	Notify(context.Context, string, string) error
}
