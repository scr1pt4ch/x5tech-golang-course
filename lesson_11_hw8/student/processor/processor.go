package processor

import "sync"

// Счётчик строк и слов
type Totals struct {
	mu    sync.Mutex
	lines int
	words int
}

func (t *Totals) Counts() (lines, words int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.lines, t.words
}

func (t *Totals) add(lines, words int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.lines += lines
	t.words += words
}

// ProcessFiles возвращает результат на каждый путь.
func ProcessFiles(paths []string, workers int) <-chan Result {
	return processFiles(paths, workers, &Totals{})
}

// ProcessFiles и счётчик из доп задания
func ProcessFilesWithTotals(paths []string, workers int) (<-chan Result, *Totals) {
	totals := &Totals{}
	return processFiles(paths, workers, totals), totals
}

func processFiles(paths []string, workers int, totals *Totals) <-chan Result {
	if workers < 1 {
		workers = 1
	}
	results := make(chan Result)
	jobs := make(chan string)

	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for path := range jobs {
				result := analyzeFile(path)
				if nil == result.Err {
					totals.add(result.Lines, result.Words)
				}
				results <- result
			}
		}()
	}

	go func() {
		for _, path := range paths {
			jobs <- path
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	return results
}
