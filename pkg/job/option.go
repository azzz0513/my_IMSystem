package job

import "time"

type (
	RetryOptions func(opts *retryOptions)

	retryOptions struct {
		timeout     time.Duration
		retryCount  int
		isRetry     IsRetryFunc
		retryJetLag RetryJetLagFunc
	}
)

func newOptions(opts ...RetryOptions) *retryOptions {
	opt := &retryOptions{
		timeout:     DefaultRetryTimeout,
		retryCount:  DefaultMaxRetryCount,
		isRetry:     RetryAlways,
		retryJetLag: RetryJetLagAlways,
	}

	for _, options := range opts {
		options(opt)
	}
	return opt
}

func WithTimeout(timeout time.Duration) RetryOptions {
	return func(opts *retryOptions) {
		if opts.timeout > 0 {
			opts.timeout = timeout
		}
	}
}

func WithMaxRetryCount(retryCount int) RetryOptions {
	return func(opts *retryOptions) {
		if retryCount > 0 {
			opts.retryCount = retryCount
		}
	}
}

func WithIsRetry(isRetry IsRetryFunc) RetryOptions {
	return func(opts *retryOptions) {
		if isRetry != nil {
			opts.isRetry = isRetry
		}
	}
}

func WithRetryJetLag(retryJetLag RetryJetLagFunc) RetryOptions {
	return func(opts *retryOptions) {
		if retryJetLag != nil {
			opts.retryJetLag = retryJetLag
		}
	}
}
