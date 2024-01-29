package client

import (
	"github.com/valyala/fasthttp"
)

func MakeRequest(method string, url string, headers map[string]string, body []byte) ([]byte, error) {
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

	if err := fasthttp.Do(req, resp); err != nil {
		return nil, err
	}

	return resp.Body(), nil
}
