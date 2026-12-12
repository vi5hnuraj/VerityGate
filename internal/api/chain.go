package api

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"veritygate/internal/rpc"
)

// handleChain reports live node status for the selected Gno.land network.
func (s *Server) handleChain(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	chainID := uint64(1)
	endpoint := s.Config.MainnetRPC
	if raw := r.URL.Query().Get("chainId"); raw != "" {
		parsed, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid chainId"})
			return
		}
		chainID = parsed
		if parsed == 2 {
			endpoint = s.Config.TestnetRPC
		}
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	status, err := rpc.NewClient(endpoint).GetStatus(ctx)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]interface{}{
			"status":   "unknown",
			"chain_id": chainID,
			"error":    err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"status":              "ok",
		"chain_id":            chainID,
		"network":             status.NodeInfo.Network,
		"moniker":             status.NodeInfo.Moniker,
		"latest_block_height": status.SyncInfo.LatestBlockHeight,
		"latest_block_time":   status.SyncInfo.LatestBlockTime,
		"catching_up":         status.SyncInfo.CatchingUp,
	})
}
