package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/libp2p/go-libp2p"
	pubsub "github.com/libp2p/go-libp2p-pubsub"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/pion/mdns/v2"
)

func main() {

	directory := flag.String("dir", "/", "")
	flag.Parse()

	host, err := libp2p.New(
		libp2p.ListenAddrStrings("/ip4/0.0.0.0/tcp/0"),
	)
	if err != nil {
		panic(err)
	}

	host.SetStreamHandler("/chat/0.1.0", handleStream)

	fmt.Println("Listen addresses:", host.Addrs())

	initMDNS(host,*directory)

	ctx := context.Background()
	ps, err := pubsub.NewGossipSub(ctx, host)

	JoinDir(ps,*directory)

	// wait for a SIGINT or SIGTERM signal
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	<-ch
	fmt.Println("Received signal, shutting down...")

	if err := host.Close(); err != nil {
		panic(err)
	}
}

func handleStream(stream network.Stream) {
	fmt.Println("Got a new stream!")

}
