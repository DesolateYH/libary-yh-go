package httpclient

import (
	"github.com/DesolateYH/libary-yh-go/myerrors"
	jsoniter "github.com/json-iterator/go"
	"github.com/valyala/fasthttp"
	"time"
)

type config struct {
	timeout               *time.Duration
	header                map[string]string
	requestBody           []byte
	unmarshalResponseBody any
}

type ConfigOption func(config *config)

func SetTimeout(timeout time.Duration) ConfigOption {
	return func(config *config) {
		config.timeout = &timeout
	}
}

func SetUnmarshalResponseBody(unmarshalResponseBody any) ConfigOption {
	return func(config *config) {
		config.unmarshalResponseBody = unmarshalResponseBody
	}
}

func SetHeader(key, value string) ConfigOption {
	return func(config *config) {
		if config.header == nil {
			config.header = make(map[string]string)
		}
		config.header[key] = value
	}
}

func SetRequestBody(requestBody any) ConfigOption {
	return func(config *config) {
		if requestBody != nil {
			body, err := jsoniter.Marshal(requestBody)
			if err == nil {
				config.requestBody = body
			}
		}
	}
}

func MakeRequest(method string, url string, options ...ConfigOption) (int, []byte, error) {
	req := fasthttp.AcquireRequest()
	defer fasthttp.ReleaseRequest(req)

	resp := fasthttp.AcquireResponse()
	defer fasthttp.ReleaseResponse(resp)

	req.SetRequestURI(url)
	req.Header.SetMethod(method)

	var config config
	for _, o := range options {
		o(&config)
	}

	header := config.header
	if len(header) > 0 {
		for key, value := range header {
			req.Header.Set(key, value)
		}
	}

	requestBody := config.requestBody
	if len(requestBody) > 0 {
		req.SetBody(requestBody)
	}

	switch true {
	case config.timeout != nil:
		if err := fasthttp.DoTimeout(req, resp, *config.timeout); err != nil {
			return 0, nil, myerrors.WrapError(err, myerrors.Field("req", req), myerrors.Field("resp", resp))
		}
	default:
		if err := fasthttp.Do(req, resp); err != nil {
			return 0, nil, myerrors.WrapError(err, myerrors.Field("req", req), myerrors.Field("resp", resp))
		}
	}

	unmarshalResp := config.unmarshalResponseBody
	if unmarshalResp != nil {
		err := jsoniter.Unmarshal(resp.Body(), unmarshalResp)
		if err != nil {
			return 0, nil, myerrors.WrapError(err, myerrors.Field("req", req), myerrors.Field("resp", resp))
		}
	}

	return resp.StatusCode(), resp.Body(), nil
}
