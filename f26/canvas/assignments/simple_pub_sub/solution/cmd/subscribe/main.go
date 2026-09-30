// Command subscribe follows one topic on a pub/sub server and reports the
// last message id it has seen.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"time"

	"pubsub"
)

func main() {
	server := flag.String("server", "http://localhost:8080", "pub/sub server URL")
	topic := flag.String("topic", "sports", "topic to subscribe to")
	interval := flag.Duration("interval", 2*time.Second, "polling interval")
	limit := flag.Int("limit", 50, "messages to ask for per poll")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	sub := pubsub.NewSubscriber(*server, *topic, *limit)
	fmt.Println(sub.Report())
	sub.Run(ctx, *interval, func(m pubsub.Message) {
		fmt.Printf("[#%d %s] %s\n", m.ID, m.CreatedAt.Format("15:04:05"), m.Payload)
	})
	fmt.Println(sub.Report())
}
