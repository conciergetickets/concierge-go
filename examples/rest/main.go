// List open tickets and print CSAT. Needs CONCIERGE_API_KEY and CONCIERGE_GUILD_ID.
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/conciergetickets/concierge-go"
)

func main() {
	c := concierge.NewClient()
	ctx := context.Background()
	tickets, err := c.Tickets.List(ctx, &concierge.TicketListParams{Status: "OPEN", Limit: 10})
	if err != nil {
		log.Fatal(err)
	}
	for _, t := range tickets.Tickets {
		fmt.Printf("#%d %s %s\n", t.Number, t.Status, t.Username)
	}
	s, err := c.CSAT.Summary(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("CSAT %.2f over %d responses\n", s.Average, s.Count)
}
