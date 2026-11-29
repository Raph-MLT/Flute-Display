package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

var client = &http.Client{Timeout: 10 * time.Second}

const userAgent = "flut-display/1.0 (ecran de colocation)"

var ErrNotFound = errors.New("ressource introuvable")

// requete fait un GET et vérifie le code HTTP. Si err est nil, l'appelant doit fermer resp.Body.
func requete(c *http.Client, address string) (*http.Response, error) {
	req, err := http.NewRequest("GET", address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		if resp.StatusCode == http.StatusNotFound {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("%s : code %d", address, resp.StatusCode)
	}
	return resp, nil
}

func getJSON(address string, target any) error {
	resp, err := requete(client, address)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return json.NewDecoder(resp.Body).Decode(target)
}

// getBytes lit toute la réponse, sans dépasser limite octets (protection contre une réponse énorme).
func getBytes(address string, limite int64) ([]byte, error) {
	resp, err := requete(client, address)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(io.LimitReader(resp.Body, limite))
}
