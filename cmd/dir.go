package main

import (
	"context"

	pubsub "github.com/libp2p/go-libp2p-pubsub"
)

func JoinDir(ps *pubsub.PubSub, dir string) error {
	topic, _ := ps.Join(dir)
	sub, _ := topic.Subscribe()

	go readLoop(sub)
	return nil
}

func readLoop(sub *pubsub.Subscription) {
	for {
		msg, _ := sub.Next(context.Background())
		if msg.ReceivedFrom == cr.self {
			continue
		}
	}
}
