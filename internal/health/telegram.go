package health

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

type Telegram struct{ Token, Chat string }

var tokenPattern = regexp.MustCompile(`^[0-9]+:[A-Za-z0-9_-]+$`)
var channelPattern = regexp.MustCompile(`^(-[1-9][0-9]+|@[A-Za-z][A-Za-z0-9_]{3,31})$`)

func (t Telegram) Valid() bool {
	return len(t.Token) <= 256 && len(t.Chat) <= 33 && tokenPattern.MatchString(t.Token) && channelPattern.MatchString(t.Chat)
}
func (Telegram) client() *http.Client {
	return &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}
func (t Telegram) Send(ctx context.Context, text string) error { return t.send(ctx, t.client(), text) }
func (t Telegram) send(ctx context.Context, c *http.Client, text string) error {
	if !t.Valid() {
		return errors.New("invalid Telegram token format or destination")
	}
	body := url.Values{"chat_id": {t.Chat}, "text": {text}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.telegram.org/bot"+t.Token+"/sendMessage", strings.NewReader(body.Encode()))
	if err != nil {
		return errors.New("cannot prepare Telegram request")
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := c.Do(req)
	// Transport errors can include the token in the URL.
	if err != nil {
		return errors.New("Telegram connection failed")
	}
	defer res.Body.Close()
	var reply struct {
		OK         bool
		Parameters struct {
			RetryAfter int64 `json:"retry_after"`
		}
	}
	if json.NewDecoder(io.LimitReader(res.Body, 65536)).Decode(&reply) != nil {
		return errors.New("invalid Telegram response")
	}
	if res.StatusCode != http.StatusOK || !reply.OK {
		if n := reply.Parameters.RetryAfter; n > 0 && n <= 86400 {
			return RetryAfter(time.Duration(n) * time.Second)
		}
		return errors.New("Telegram rejected the message. Check the token, destination and posting permission")
	}
	return nil
}

type RetryAfter time.Duration

func (RetryAfter) Error() string { return "Telegram rate limit reached" }
