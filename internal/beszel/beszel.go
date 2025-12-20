package beszel

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/mstcl/labrat/config"
)

var (
	BeszelToken      string
	BeszelTokenMutex sync.RWMutex
)

const (
	SystemsPath          = "/api/collections/systems/records"
	AuthWithPasswordPath = "/api/collections/users/auth-with-password"
	AuthRefreshPath      = "/api/collections/users/auth-refresh"
)

type BeszelSystems struct {
	Systems []System `json:"items"`
}

type System struct {
	Info   Info   `json:"info"`
	Name   string `json:"name"`
	Status string `json:"status"`
	Uptime string `json:"uptime"`
}

type Info struct {
	Hostname string `json:"h"`
	Kernel   string `json:"k"`
	Model    string `json:"m"`
	Cores    int    `json:"c"`
	Threads  int    `json:"t"`
	Uptime   int    `json:"u"`
}

type BeszelInitialAuthConnection struct {
	User     string
	Password string
	Host     string
}

type BeszelConnection struct {
	Token string `json:"token"`
	Host  string
}

type BeszelError struct {
	Message    string `json:"message"`
	StatusCode int    `json:"status"`
}

func (c *BeszelConnection) RefreshToken() error {
	requestUrl := fmt.Sprintf("%s%s", strings.TrimSuffix(c.Host, "/"), AuthRefreshPath)

	req, err := http.NewRequest("POST", requestUrl, nil)
	if err != nil {
		return err
	}

	BeszelTokenMutex.RLock()
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.Token))
	BeszelTokenMutex.RUnlock()

	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}

	if resp.Body != nil {
		defer resp.Body.Close()
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode != http.StatusOK {
		var decodedBody BeszelError

		if err := json.Unmarshal(body, &decodedBody); err != nil {
			return err
		}
		return fmt.Errorf("%d - %s", decodedBody.StatusCode, decodedBody.Message)
	}

	var decodedBody BeszelConnection
	decodedBody.Host = c.Host

	if err := json.Unmarshal(body, &decodedBody); err != nil {
		return err
	}

	BeszelTokenMutex.Lock()
	BeszelToken = decodedBody.Token
	BeszelTokenMutex.Unlock()

	return nil
}

func (c *BeszelInitialAuthConnection) GetToken() (*BeszelConnection, error) {
	requestUrl := fmt.Sprintf("%s%s", strings.TrimSuffix(c.Host, "/"), AuthWithPasswordPath)

	resBody := []byte(fmt.Sprintf(`{"identity":"%s","password":"%s"}`, config.BeszelUser, config.BeszelPassword))

	req, err := http.NewRequest("POST", requestUrl, bytes.NewBuffer(resBody))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.Body != nil {
		defer resp.Body.Close()
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		var decodedBody BeszelError

		if err := json.Unmarshal(body, &decodedBody); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("%d - %s", decodedBody.StatusCode, decodedBody.Message)
	}

	var decodedBody BeszelConnection
	decodedBody.Host = c.Host

	if err := json.Unmarshal(body, &decodedBody); err != nil {
		return nil, err
	}

	return &decodedBody, nil
}

func (c *BeszelConnection) StartBeszelAuthRefreshRoutine() error {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		if err := c.RefreshToken(); err != nil {
			fmt.Fprintf(os.Stderr, "beszel token refresh: %v", err)
		}
	}

	return nil
}

func (c *BeszelConnection) GetSystems() (*BeszelSystems, error) {
	requestUrl := fmt.Sprintf("%s%s", strings.TrimSuffix(c.Host, "/"), SystemsPath)

	req, err := http.NewRequest("GET", requestUrl, nil)
	if err != nil {
		return nil, err
	}

	BeszelTokenMutex.RLock()
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.Token))
	BeszelTokenMutex.RUnlock()

	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.Body != nil {
		defer resp.Body.Close()
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		var decodedBody BeszelError

		if err := json.Unmarshal(body, &decodedBody); err != nil {
			return nil, err
		}

		return nil, fmt.Errorf("%d - %s", decodedBody.StatusCode, decodedBody.Message)
	}

	var decodedBody BeszelSystems

	if err := json.Unmarshal(body, &decodedBody); err != nil {
		return nil, err
	}

	for idx, s := range decodedBody.Systems {
		if s.Info.Uptime < 3600 {
			decodedBody.Systems[idx].Uptime = fmt.Sprintf("%dm", int(s.Info.Uptime/60))
		} else if s.Info.Uptime < 86400 {
			decodedBody.Systems[idx].Uptime = fmt.Sprintf("%dh", int(s.Info.Uptime/60/60))
		} else {
			decodedBody.Systems[idx].Uptime = fmt.Sprintf("%dd", int(s.Info.Uptime/60/60/24))
		}
	}

	return &decodedBody, nil
}
