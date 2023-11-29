package vastai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

const baseURL = "https://console.vast.ai/api/v0"

func do(method string, action string, reqBody any, respBody any) error {
	path, err := url.JoinPath(baseURL, action)
	if err != nil {
		return fmt.Errorf("url.JoinPath: %w", err)
	}

	var reqBodyR io.Reader
	if reqBody != nil {
		buf := new(bytes.Buffer)
		if err := json.NewEncoder(buf).Encode(reqBody); err != nil {
			return err
		}
		reqBodyR = buf
	}

	req, err := http.NewRequest(method, path, reqBodyR)
	if err != nil {
		return err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if respBody != nil {
		if err := json.NewDecoder(resp.Body).Decode(respBody); err != nil {
			return err
		}
	}

	return nil
}
