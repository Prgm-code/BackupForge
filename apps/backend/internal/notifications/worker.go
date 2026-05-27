package notifications

import "context"

type Worker struct{}

func (Worker) Run(ctx context.Context) {
	<-ctx.Done()
}
