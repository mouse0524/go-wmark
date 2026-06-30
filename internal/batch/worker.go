package batch

import "fmt"

type Processor func(input, output string) error

type Result struct {
	Input  string
	Output string
	Err    error
}

func RunBatch(files []string, inDir, outDir string, concurrency int, processor Processor) error {
	if processor == nil {
		return fmt.Errorf("processor is nil")
	}
	if concurrency < 1 {
		concurrency = 1
	}

	sem := make(chan struct{}, concurrency)
	results := make(chan Result, len(files))

	for _, f := range files {
		sem <- struct{}{}
		go func(in string) {
			defer func() { <-sem }()
			out := mapPath(in, inDir, outDir)
			err := processor(in, out)
			results <- Result{Input: in, Output: out, Err: err}
		}(f)
	}

	var errs []error
	for i := 0; i < len(files); i++ {
		r := <-results
		if r.Err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", r.Input, r.Err))
		}
	}

	if len(errs) > 0 {
		for _, e := range errs {
			fmt.Printf("FAIL: %v\n", e)
		}
		return fmt.Errorf("%d files failed", len(errs))
	}
	return nil
}
