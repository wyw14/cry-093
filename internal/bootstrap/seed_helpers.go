package bootstrap

import (
	"github.com/wyw14/cry-093/internal/domain/community"
	"time"
)

func communityUser(id, communityID, name string, skills []string, now time.Time) community.User {
	return community.NewUser(id, communityID, name, skills, now)
}
