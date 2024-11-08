package httpclient

import (
	"github.com/valyala/fasthttp"
	"time"
)

type config struct {
	timeout *time.Duration
}

type ConfigOption func(config *config)

func (c config) getTimeout() *time.Duration {
	return c.timeout
}

func SetTimeout(timeout time.Duration) ConfigOption {
	return func(config *config) {
		config.timeout = &timeout
	}
}

func MakeRequest(method string, url string, headers map[string]string, body []byte, options ...ConfigOption) (int, []byte, error) {
	req := fasthttp.AcquireRequest()
	defer fasthttp.ReleaseRequest(req)

	resp := fasthttp.AcquireResponse()
	defer fasthttp.ReleaseResponse(resp)

	req.SetRequestURI(url)
	req.Header.SetMethod(method)

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	req.SetBody(body)

	var config config
	for _, o := range options {
		o(&config)
	}

	switch true {
	case config.timeout != nil:
		if err := fasthttp.DoTimeout(req, resp, *config.getTimeout()); err != nil {
			return 0, nil, err
		}
	default:
		if err := fasthttp.Do(req, resp); err != nil {
			return 0, nil, err
		}
	}

	return resp.StatusCode(), resp.Body(), nil
}
