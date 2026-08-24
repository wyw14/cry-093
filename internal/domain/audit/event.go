package audit

import "time"

type Event struct {
	ID, ActorID, Source, Entity, EntityID, Reason string
	Before, After                                 map[string]string
	At                                            time.Time
}

func New(id, actor, source, entity, entityID, reason string, before, after map[string]string, at time.Time) Event {
	return Event{ID: id, ActorID: actor, Source: source, Entity: entity, EntityID: entityID, Reason: reason, Before: clone(before), After: clone(after), At: at.UTC()}
}
func clone(in map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range in {
		out[k] = v
	}
	return out
}
