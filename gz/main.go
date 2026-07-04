package gz

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/coval3nte/go-bd-gravityzone/jsonrpc"
)

type GravityZone struct {
	apiUrl string
	apiKey string
	debug  *log.Logger
}

func NewGravityZone(apiUrl, apiKey string) *GravityZone {
	return &GravityZone{
		apiUrl: apiUrl,
		apiKey: apiKey,
	}
}

func (g *GravityZone) SetDebug(l *log.Logger) {
	g.debug = l
}

type networkReq interface {
	GetApiVersion() string
}

func NewRequest[T networkReq](
	g *GravityZone,
	apiPath string,
	body jsonrpc.Request[T],
	client *http.Client,
) ([]byte, error) {
	endpoint := fmt.Sprintf(apiPath, body.Params.GetApiVersion())
	marshaled, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", g.apiUrl+endpoint, bytes.NewBuffer(marshaled))
	if err != nil {
		return nil, err
	}

	req.SetBasicAuth(g.apiKey, "")
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("Accept", "application/json")

	httpClient := client
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}

	if g.debug != nil {
		g.debug.Printf("-> POST %s\n  method: %s\n  body: %s\n", g.apiUrl+endpoint, body.Method, string(marshaled))
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if g.debug != nil {
		g.debug.Printf("← %d\n  body: %s\n", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}
