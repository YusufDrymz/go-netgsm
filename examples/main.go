package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	netgsm "github.com/YusufDrymz/go-netgsm"
)

func main() {
	client := netgsm.New(netgsm.Config{
		UserCode: "your-usercode",
		Password: "your-api-password",
		Header:   "YOUR_HEADER", // approved sender name
	}, netgsm.WithTimeout(10*time.Second))

	res, err := client.Send(context.Background(), netgsm.SMS{
		To:   []string{"5301112233", "5304445566"},
		Text: "Merhaba dünya",
	})
	if err != nil {
		switch {
		case errors.Is(err, netgsm.ErrInvalidHeader):
			fmt.Println("sender header is not approved")
		case errors.Is(err, netgsm.ErrSystem):
			fmt.Println("provider error, safe to retry")
		default:
			fmt.Println("send failed:", err)
		}
		return
	}
	fmt.Println("queued, job id:", res.JobID)
}
