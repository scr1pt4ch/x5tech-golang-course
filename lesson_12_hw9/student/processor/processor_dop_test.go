package processor

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestWaitLineCanceledWithZeroDelay(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	assert.ErrorIs(t, waitLine(ctx, 0), context.Canceled,
		"waitLine с отменённым контекстом и нулевой задержкой")
}

func TestProcessFilesWithLongTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	paths := []string{fixture("orders-a.txt"), fixture("orders-b.txt"), fixture("empty.txt")}

	results, done := ProcessFiles(ctx, paths, 3, 0)
	var got []Result
	for result := range results {
		got = append(got, result)
	}
	awaitDone(t, done)

	assert.ElementsMatch(t, []Result{
		{Path: paths[0], Lines: 3, Words: 5},
		{Path: paths[1], Lines: 2, Words: 4},
		{Path: paths[2]},
	}, got, "ProcessFiles(%v, 3, 0) с общим таймаутом 5s", paths)
	assert.NoError(t, ctx.Err(), "контекст после обработки должен оставаться активным до cancel()")
}
