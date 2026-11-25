package processor_test

import (
	"io/fs"
	"path/filepath"
	"testing"

	"example.com/lesson11/files/processor"
	"github.com/stretchr/testify/assert"
)

func TestProcessFilesHandlesMissingAndRepeatedPaths(t *testing.T) {
	pathA := filepath.Join("..", "testdata", "orders-a.txt")
	pathB := filepath.Join("..", "testdata", "orders-b.txt")
	missing := filepath.Join(t.TempDir(), "missing.txt")
	paths := []string{pathA, missing, pathB, pathA}

	var successful []processor.Result
	var failedPaths []string
	for result := range processor.ProcessFiles(paths, 0) {
		if nil != result.Err {
			assert.ErrorIs(t, result.Err, fs.ErrNotExist, "ProcessFiles(%v, 0), путь %q", paths, result.Path)
			failedPaths = append(failedPaths, result.Path)
			continue
		}
		successful = append(successful, result)
	}

	assert.Equal(t, []string{missing}, failedPaths, "ProcessFiles(%v, 0), пути с ошибками", paths)
	assert.ElementsMatch(t, []processor.Result{
		{Path: pathA, Lines: 3, Words: 5},
		{Path: pathB, Lines: 2, Words: 4},
		{Path: pathA, Lines: 3, Words: 5},
	}, successful, "ProcessFiles(%v, 0), успешные результаты", paths)
}

func TestProcessFilesClosesChannelForEmptyInput(t *testing.T) {
	result, ok := <-processor.ProcessFiles(nil, 3)
	assert.False(t, ok, "ProcessFiles(nil, 3), ожидался закрытый канал, получено %+v", result)
}

func TestProcessFilesWithTotalsCountsSampleFiles(t *testing.T) {
	paths := []string{
		filepath.Join("..", "testdata", "orders-a.txt"),
		filepath.Join("..", "testdata", "orders-b.txt"),
		filepath.Join("..", "testdata", "empty.txt"),
	}
	results, totals := processor.ProcessFilesWithTotals(paths, 3)
	for result := range results {
		assert.NoError(t, result.Err, "ProcessFilesWithTotals(%v, 3), путь %q", paths, result.Path)
	}

	lines, words := totals.Counts()
	assert.Equal(t, 5, lines, "ProcessFilesWithTotals(%v, 3), сумма строк", paths)
	assert.Equal(t, 9, words, "ProcessFilesWithTotals(%v, 3), сумма слов", paths)
}
