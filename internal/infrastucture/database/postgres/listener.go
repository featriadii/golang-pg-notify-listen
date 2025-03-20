package postgres

import (
	"fmt"
	"log"
	"time"

	"github.com/lib/pq"
)

func StartListening(dsn string) {
	listener := pq.NewListener(dsn, 10*time.Second, time.Minute, nil)
	err := listener.Listen("data_change")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Listening for notifications on channel 'data_change'...")

	for {
		select {
		case notification := <-listener.Notify:
			if notification != nil {
				fmt.Printf("Received notification: %s\n", notification.Extra)
				// Call your specific function here
				handleNotification(notification.Extra)
			}
		}
	}
}

func handleNotification(data string) {
	// Implement your logic here
	fmt.Println("Handling notification for data:", data)
}
