package tasks

import (
	cryptorand "crypto/rand"
	"encoding/binary"
	"fmt"
	"github.com/avast/retry-go"
	"go.uber.org/zap"
	rand "math/rand"
	"time"
)

var delay = 5000

func init() {
	var b [8]byte
	_, err := cryptorand.Read(b[:])
	if err != nil {
		panic("cannot seed math/rand package with cryptographically secure random number generator")
	}
	rand.Seed(int64(binary.LittleEndian.Uint64(b[:])))
}

func Task(id uint64, logger *zap.Logger) error {
	logger.Info("Executing task", zap.Uint64("task_id", id))
	n := rand.Intn(10)
	time.Sleep(time.Second)
	if n > 5 {
		return fmt.Errorf("error")
	}
	logger.Info("Task executed", zap.Uint64("task_id", id))
	return nil
}

func ExecuteTask(id uint64, logger *zap.Logger) error {
	go func() {
		retry.Do(
			func() error {
				err := Task(id, logger)
				if err != nil {
					logger.Info("Task failed", zap.Uint64("task_id", id), zap.Int("retry_delay", delay))
				}
				return err
			}, retry.Delay(time.Duration(delay)*time.Millisecond),
		)
	}()
	return nil
}
