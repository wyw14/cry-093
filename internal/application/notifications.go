package application

import "context"

type LocalNotifier struct{ Messages map[string][]string }

func (n *LocalNotifier) Notify(_ context.Context, user, message string) error {
	if n.Messages == nil {
		n.Messages = map[string][]string{}
	}
	n.Messages[user] = append(n.Messages[user], message)
	return nil
}
