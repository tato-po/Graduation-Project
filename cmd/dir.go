package main

import (
	"context"

	pubsub "github.com/libp2p/go-libp2p-pubsub"
)

func JoinDir(ps *pubsub.PubSub, dir string) error {
	topic, _ := ps.Join(dir)
	sub, _ := topic.Subscribe()

	go readLoop(sub)

	// go func() {
	// 	i:=1
	// 	for {
	// 		topic.Publish(context.Background(), []byte("hello"+string(i)))
	// 		time.Sleep(1 * time.Second)
	// 		i++
	// 	}
	// }()

	return nil
}

func readLoop(sub *pubsub.Subscription) {
	times := 1

	for {
		println(" listening pub ", times)
		times++
		msg, _ := sub.Next(context.Background())
		//json.Unmarshal(msg)
		println(string(msg.Data))
	}
}
