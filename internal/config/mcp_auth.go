package config

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// MCPOAuth describes an Authorization Code flow for an MCP server.
type MCPOAuth struct {
	ClientID     string   `json:"clientId"`
	ClientSecret string   `json:"clientSecret,omitempty"`
	AuthURL      string   `json:"authUrl"`
	TokenURL     string   `json:"tokenUrl"`
	Scopes       []string `json:"scopes,omitempty"`
	RedirectURI  string   `json:"redirectUri,omitempty"`
}

type mcpToken struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token,omitempty"`
	ExpiresAt    int64  `json:"expires_at,omitempty"`
}

type mcpTokenStore map[string]mcpToken

func tokenFile() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".xcli", "mcp-tokens.json")
	}
	return filepath.Join(home, ".xcli", "mcp-tokens.json")
}

func loadTokens() mcpTokenStore {
	tokens := mcpTokenStore{}
	data, err := os.ReadFile(tokenFile())
	if err == nil {
		_ = json.Unmarshal(data, &tokens)
	}
	return tokens
}

func saveToken(server string, token mcpToken) error {
	tokens := loadTokens()
	tokens[server] = token
	data, err := json.MarshalIndent(tokens, "", "  ")
	if err != nil {
		return err
	}
	path := tokenFile()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func expandEnv(value string) string {
	if strings.HasPrefix(value, "${") && strings.HasSuffix(value, "}") {
		return os.Getenv(value[2 : len(value)-1])
	}
	if strings.HasPrefix(value, "{env:") && strings.HasSuffix(value, "}") {
		return os.Getenv(value[5 : len(value)-1])
	}
	return value
}

// MCPHeaders builds the HTTP headers for an MCP server, including API key or
// cached OAuth bearer token. It performs a web sign-in if OAuth is configured
// and no valid token is cached.
func MCPHeaders(name string, server MCPServer) map[string]string {
	headers := map[string]string{}
	for key, value := range server.Headers {
		headers[key] = expandEnv(value)
	}
	if server.APIKey != "" {
		headers["Authorization"] = "Bearer " + expandEnv(server.APIKey)
	}
	if server.OAuth != nil {
		tokens := loadTokens()
		if token, ok := tokens[name]; ok && token.AccessToken != "" && (token.ExpiresAt == 0 || time.Now().Unix() < token.ExpiresAt) {
			headers["Authorization"] = "Bearer " + token.AccessToken
		} else if err := MCPSignIn(name, server); err != nil {
			logMCPAuthError(name, err)
		} else if token, ok := loadTokens()[name]; ok {
			headers["Authorization"] = "Bearer " + token.AccessToken
		}
	}
	return headers
}

func logMCPAuthError(name string, err error) {
	_, _ = fmt.Fprintf(os.Stderr, "MCP %s sign-in failed: %v\n", name, err)
}

// MCPSignIn runs a browser-based OAuth Authorization Code flow and caches the token.
func MCPSignIn(name string, server MCPServer) error {
	oauth := server.OAuth
	if oauth == nil || oauth.AuthURL == "" || oauth.TokenURL == "" || oauth.ClientID == "" {
		return fmt.Errorf("server %s has no OAuth configuration", name)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer listener.Close()
	redirectURI := oauth.RedirectURI
	if redirectURI == "" {
		redirectURI = "http://" + listener.Addr().String() + "/callback"
	}

	state := fmt.Sprintf("%d", time.Now().UnixNano())
	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("state") != state {
			http.Error(w, "invalid state", http.StatusBadRequest)
			errCh <- fmt.Errorf("invalid OAuth state")
			return
		}
		code := r.URL.Query().Get("code")
		if code == "" {
			http.Error(w, "missing code", http.StatusBadRequest)
			errCh <- fmt.Errorf("missing OAuth code")
			return
		}
		fmt.Fprintln(w, "Sign-in complete. You can close this window.")
		codeCh <- code
	})
	go func() {
		if err := http.Serve(listener, mux); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	params := url.Values{
		"client_id":     {oauth.ClientID},
		"redirect_uri":  {redirectURI},
		"response_type": {"code"},
		"state":         {state},
	}
	if len(oauth.Scopes) > 0 {
		params.Set("scope", strings.Join(oauth.Scopes, " "))
	}
	authURL := oauth.AuthURL
	if strings.Contains(authURL, "?") {
		authURL += "&" + params.Encode()
	} else {
		authURL += "?" + params.Encode()
	}
	if err := exec.Command("xdg-open", authURL).Start(); err != nil {
		return fmt.Errorf("could not open browser: %w", err)
	}

	select {
	case code := <-codeCh:
		return exchangeMCPCode(name, server, code, redirectURI)
	case err := <-errCh:
		return err
	case <-time.After(5 * time.Minute):
		return fmt.Errorf("OAuth sign-in timed out")
	}
}

func exchangeMCPCode(name string, server MCPServer, code, redirectURI string) error {
	oauth := server.OAuth
	form := url.Values{
		"grant_type":   {"authorization_code"},
		"code":         {code},
		"redirect_uri": {redirectURI},
		"client_id":    {oauth.ClientID},
	}
	if oauth.ClientSecret != "" {
		form.Set("client_secret", oauth.ClientSecret)
	}
	req, err := http.NewRequest(http.MethodPost, oauth.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("token exchange failed with status %d", res.StatusCode)
	}
	var exchanged struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int64  `json:"expires_in"`
	}
	if err := json.NewDecoder(res.Body).Decode(&exchanged); err != nil {
		return err
	}
	if exchanged.AccessToken == "" {
		return fmt.Errorf("no access token returned")
	}
	token := mcpToken{AccessToken: exchanged.AccessToken, RefreshToken: exchanged.RefreshToken}
	if exchanged.ExpiresIn > 0 {
		token.ExpiresAt = time.Now().Unix() + exchanged.ExpiresIn
	}
	return saveToken(name, token)
}
