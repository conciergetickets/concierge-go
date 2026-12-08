// Call Tools API operations. Needs CONCIERGE_MCP_KEY and CONCIERGE_GUILD_ID.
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
	res, err := c.Tools.ListAgents(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(res.Text())
	// Generic form, for any tool by name:
	if _, err := c.Tools.Call(ctx, "add_tag", map[string]any{"ticketId": "TICKET_UUID", "tag": "vip"}); err != nil {
		log.Fatal(err)
	}
}
