package rpc

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
)

// abciQueryResult mirrors the Tendermint ABCI query envelope. Gno nodes have
// shipped both flat and ResponseBase-nested shapes, so both are decoded.
type abciQueryResult struct {
	Response struct {
		ResponseBase struct {
			Data string `json:"Data"`
			Log  string `json:"Log"`
		} `json:"ResponseBase"`
		Data      string `json:"Data"`
		Value     string `json:"Value"`
		Log       string `json:"Log"`
		Height    string `json:"Height"`
		Codespace string `json:"Codespace"`
	} `json:"response"`
}

// Query performs an ABCI query with raw data bytes.
func (c *Client) Query(ctx context.Context, path string, data []byte, height uint64) ([]byte, error) {
	params := map[string]interface{}{
		"path":  path,
		"data":  base64.StdEncoding.EncodeToString(data),
		"prove": false,
	}
	if height > 0 {
		params["height"] = strconv.FormatUint(height, 10)
	}

	raw, err := c.Call(ctx, "abci_query", params)
	if err != nil {
		return nil, err
	}

	var res abciQueryResult
	if err := json.Unmarshal(raw, &res); err != nil {
		return nil, fmt.Errorf("unmarshaling ABCI response: %w", err)
	}

	encoded := res.Response.ResponseBase.Data
	if encoded == "" {
		encoded = res.Response.Data
	}
	if encoded == "" {
		encoded = res.Response.Value
	}
	if encoded == "" {
		return nil, fmt.Errorf("empty ABCI response for %s", path)
	}

	out, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("decoding ABCI payload: %w", err)
	}
	return out, nil
}

// EvalRealm evaluates an expression against a Gno realm using vm/qeval.
func (c *Client) EvalRealm(ctx context.Context, expression string) (string, error) {
	out, err := c.Query(ctx, "/vm/qeval", []byte(expression), 0)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// RenderRealm renders a Gno realm using vm/qrender.
func (c *Client) RenderRealm(ctx context.Context, pkgPath string) (string, error) {
	out, err := c.Query(ctx, "/vm/qrender", []byte(pkgPath), 0)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// GetLatestHeight returns the latest block height reported by the node.
func (c *Client) GetLatestHeight(ctx context.Context) (uint64, error) {
	status, err := c.GetStatus(ctx)
	if err != nil {
		return 0, err
	}
	height, err := strconv.ParseUint(status.SyncInfo.LatestBlockHeight, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parsing latest block height %q: %w", status.SyncInfo.LatestBlockHeight, err)
	}
	return height, nil
}
