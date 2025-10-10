package rpc

import "net/http"

type Client struct {
	http     *http.Client
	endpoint string
}

func NewClient(endpoint string, httpClient *http.Client) Client {
	return Client{
		http:     httpClient,
		endpoint: endpoint,
	}
}
