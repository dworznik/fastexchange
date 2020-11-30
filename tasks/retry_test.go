package tasks

import (
	"fmt"
	"github.com/avast/retry-go"
	"math/rand"
	"testing"
	"time"
)

func TestName(t *testing.T) {
	rand.Seed(time.Now().UTC().UnixNano())
	retry.Do(
		func() error {
			n := rand.Intn(10)
			fmt.Printf("Trying %d\n", n)
			time.Sleep(time.Second)
			if n > 5 {
				return fmt.Errorf("error")
			}
			return nil
		}, retry.Delay(5*time.Second),
	)

}
