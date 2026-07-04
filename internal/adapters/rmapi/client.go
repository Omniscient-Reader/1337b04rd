package rmapi

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
)

type RMCharacter struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Image string `json:"image"`
}

type RMAdapter struct {
	TotalAvatars int
}

func NewRMAdapter() *RMAdapter {
	return &RMAdapter{TotalAvatars: 826} // The Rick and Morty API contains 826 specific character vectors
}

func (a *RMAdapter) FetchRandomCharacter(ctx context.Context) (int, string, string, error) {
	n, _ := rand.Int(rand.Reader, big.NewInt(int64(a.TotalAvatars)))
	charID := int(n.Int64()) + 1

	url := fmt.Sprintf("https://rickandmortyapi.com/api/character/%d", charID)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return 0, "", "", err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, "", "", err
	}
	defer resp.Body.Close()

	var char RMCharacter
	if err := json.NewDecoder(resp.Body).Decode(&char); err != nil {
		return 0, "", "", err
	}

	return char.ID, char.Name, char.Image, nil
}
