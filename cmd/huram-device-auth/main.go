package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"
)

const (
	deviceURL = "https://github.com/login/device/code"
	tokenURL  = "https://github.com/login/oauth/access_token"
)

type tokenResponse struct {
	AccessToken  string `json:"access_token,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
	TokenType    string `json:"token_type,omitempty"`
	Scope        string `json:"scope,omitempty"`
	Error        string `json:"error,omitempty"`
	Description  string `json:"error_description,omitempty"`
	Interval     int    `json:"interval,omitempty"`
	DeviceCode   string `json:"device_code,omitempty"`
	UserCode     string `json:"user_code,omitempty"`
	Verification string `json:"verification_uri,omitempty"`
}

func main() {
	if len(os.Args) < 3 {
		fatal("usage: huram-device-auth <device|refresh> <client-id> [refresh-token]")
	}

	var response tokenResponse
	var err error
	switch os.Args[1] {
	case "device":
		response, err = device(os.Args[2])
	case "refresh":
		response, err = refresh(os.Args[2], os.Args[3:])
	default:
		fatal("unknown command: " + os.Args[1])
	}
	if err != nil {
		fatal(err.Error())
	}
	if err := json.NewEncoder(os.Stdout).Encode(response); err != nil {
		fatal(err.Error())
	}
}

func device(clientID string) (tokenResponse, error) {
	form := url.Values{"client_id": {clientID}}
	var out tokenResponse
	if err := post(deviceURL, form, &out); err != nil {
		return out, err
	}
	if out.DeviceCode == "" || out.UserCode == "" || out.Verification == "" {
		return out, errors.New("github returned an incomplete device-code response")
	}
	fmt.Fprintf(os.Stderr, "DEVICE AUTHORIZATION URL: %s\nDEVICE AUTHORIZATION CODE: %s\n", out.Verification, out.UserCode)
	interval := time.Duration(out.Interval) * time.Second
	if interval <= 0 {
		interval = 5 * time.Second
	}
	for {
		form := url.Values{
			"client_id":   {clientID},
			"device_code": {out.DeviceCode},
			"grant_type":  {"urn:ietf:params:oauth:grant-type:device_code"},
		}
		var token tokenResponse
		if err := post(tokenURL, form, &token); err != nil {
			return token, err
		}
		if token.Error == "" {
			return token, validate(token, "device token")
		}
		switch token.Error {
		case "authorization_pending":
		case "slow_down":
			interval += 5 * time.Second
		default:
			return token, oauthError(token)
		}
		time.Sleep(interval)
	}
}

func refresh(clientID string, args []string) (tokenResponse, error) {
	if len(args) != 1 {
		return tokenResponse{}, errors.New("refresh requires a refresh token")
	}
	form := url.Values{
		"client_id":     {clientID},
		"grant_type":    {"refresh_token"},
		"refresh_token": {args[0]},
	}
	var out tokenResponse
	if err := post(tokenURL, form, &out); err != nil {
		return out, err
	}
	if out.Error != "" {
		return out, oauthError(out)
	}
	return out, validate(out, "refreshed token")
}

func post(endpoint string, form url.Values, out *tokenResponse) error {
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewBufferString(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("github oauth response: %w", err)
	}
	if res.StatusCode >= 400 {
		return fmt.Errorf("github oauth HTTP %s: %s", res.Status, string(body))
	}
	return nil
}

func validate(out tokenResponse, kind string) error {
	if out.AccessToken == "" || out.RefreshToken == "" {
		return fmt.Errorf("github returned an incomplete %s response", kind)
	}
	return nil
}

func oauthError(out tokenResponse) error {
	if out.Description != "" {
		return fmt.Errorf("github oauth %s: %s", out.Error, out.Description)
	}
	return errors.New("github oauth " + out.Error)
}

func fatal(message string) {
	fmt.Fprintln(os.Stderr, message)
	os.Exit(1)
}
