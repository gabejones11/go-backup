package drive

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gabejones11/go-cloud-backup-cli/internal/logger"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

const (
	tokenFile   = "token.json"
	redirectURL = "http://localhost:8080"
	oauthState  = "state-token"
)

// findCredentialsFile finds the client secret file in the current directory.
func findCredentialsFile() (string, error) {
	matches, err := filepath.Glob("client_secret_*.json")
	if err != nil {
		return "", fmt.Errorf("error finding credentials file: %w", err)
	}
	if len(matches) == 0 {
		return "", fmt.Errorf("no client_secret_*.json file found in the current directory")
	}
	if len(matches) > 1 {
		return "", fmt.Errorf("multiple client_secret_*.json files found, please specify one")
	}
	return matches[0], nil
}

// newDriveService initializes a Google Drive client using OAuth2.
// On first run, it will prompt you to authorize in the browser and
// save a token to token.json. On later runs, it reuses that token.
func newDriveService(ctx context.Context) (*drive.Service, error) {
	credentialsFile, err := findCredentialsFile()
	if err != nil {
		return nil, err
	}

	b, err := os.ReadFile(credentialsFile)
	if err != nil {
		return nil, fmt.Errorf("unable to read client secret file %q: %w", credentialsFile, err)
	}

	// We request DriveFileScope (access to files created/used by this app),
	// you can change to drive.DriveScope if you need full Drive access.
	config, err := google.ConfigFromJSON(b, drive.DriveFileScope)
	if err != nil {
		return nil, fmt.Errorf("unable to parse client secret file to config: %w", err)
	}

	tok, err := tokenFromFile(tokenFile)
	if err != nil {
		// No saved token yet, go through browser auth.
		tok, err = getTokenFromWeb(ctx, config)
		if err != nil {
			return nil, err
		}
		if err := saveToken(tokenFile, tok); err != nil {
			return nil, err
		}
	}

	client := config.Client(ctx, tok)
	srv, err := drive.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("unable to retrieve Drive client: %w", err)
	}
	return srv, nil
}

func getTokenFromWeb(ctx context.Context, config *oauth2.Config) (*oauth2.Token, error) {
	// Use a local redirect URL for the OAuth callback
	config.RedirectURL = redirectURL

	authURL := config.AuthCodeURL(oauthState, oauth2.AccessTypeOffline)

	logger.Warning("------------------------------------------------------------------------")
	logger.Warning("First-time Google Drive authorization required.")
	logger.Infoln("1) Open the following link in your browser:")
	logger.Infoln("")
	logger.Infoln("%s", authURL)
	logger.Infoln("")
	logger.Infoln("2) Authorize the application. You will be redirected to %s and the tool will continue automatically.", redirectURL)
	logger.Warning("------------------------------------------------------------------------")

	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("state") != oauthState {
			http.Error(w, "state mismatch", http.StatusBadRequest)
			errCh <- fmt.Errorf("oauth state mismatch")
			return
		}

		code := r.URL.Query().Get("code")
		if code == "" {
			http.Error(w, "missing code", http.StatusBadRequest)
			errCh <- fmt.Errorf("missing code in callback")
			return
		}

		fmt.Fprintln(w, "Authentication complete. You can close this window and return to the terminal.")

		codeCh <- code
	})

	srv := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- fmt.Errorf("local HTTP server error: %w", err)
		}
	}()

	var code string
	select {
	case c := <-codeCh:
		code = c
	case err := <-errCh:
		_ = shutdownServer(ctx, srv)
		return nil, err
	case <-ctx.Done():
		_ = shutdownServer(context.Background(), srv)
		return nil, fmt.Errorf("context canceled while waiting for OAuth callback: %w", ctx.Err())
	}

	if err := shutdownServer(ctx, srv); err != nil {
		return nil, err
	}

	tok, err := config.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("unable to retrieve token from web: %w", err)
	}
	return tok, nil
}

func shutdownServer(ctx context.Context, srv *http.Server) error {
	shutdownCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("error shutting down local HTTP server: %w", err)
	}
	return nil
}

func tokenFromFile(path string) (*oauth2.Token, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var token oauth2.Token
	if err := json.NewDecoder(f).Decode(&token); err != nil {
		return nil, fmt.Errorf("unable to decode token from %s: %w", path, err)
	}
	return &token, nil
}

func saveToken(path string, token *oauth2.Token) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil && !os.IsExist(err) {
		return fmt.Errorf("unable to create directory for token file: %w", err)
	}

	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("unable to cache OAuth token: %w", err)
	}
	defer f.Close()

	if err := json.NewEncoder(f).Encode(token); err != nil {
		return fmt.Errorf("unable to encode token to %s: %w", path, err)
	}

	logger.Success("Saved OAuth token to %s", path)
	return nil
}
