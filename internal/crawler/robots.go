package crawler

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/temoto/robotstxt"
)

const (
	robotsLifetime = time.Hour
	maxRobotsSize  = 512 << 10
	robotsPath     = "/robots.txt"
)

type robotsRules struct {
	data      *robotstxt.RobotsData
	expiresAt time.Time
}

func (r robotsRules) allows(address *url.URL, botName string) bool {
	return r.data == nil || r.data.TestAgent(address.RequestURI(), botName)
}

type robotsCache struct {
	mu    sync.Mutex
	rules map[string]robotsRules
}

func newRobotsCache() *robotsCache {
	return &robotsCache{rules: map[string]robotsRules{}}
}

func (c *robotsCache) get(origin string) (robotsRules, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	rules, known := c.rules[origin]
	return rules, known && time.Now().Before(rules.expiresAt)
}

func (c *robotsCache) put(origin string, data *robotstxt.RobotsData) robotsRules {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	for known, rules := range c.rules {
		if now.After(rules.expiresAt) {
			delete(c.rules, known)
		}
	}
	rules := robotsRules{data: data, expiresAt: now.Add(robotsLifetime)}
	c.rules[origin] = rules
	return rules
}

func (c *Client) checkRobots(ctx context.Context, address *url.URL) error {
	key := origin(address)
	rules, known := c.robots.get(key)
	if !known {
		data, err := retry(ctx, c.pace, address.Host, func() (*robotstxt.RobotsData, error) {
			return c.fetchRobots(ctx, key)
		})
		if err != nil {
			return err
		}
		rules = c.robots.put(key, data)
	}
	if !rules.allows(address, c.botName) {
		return &BlockedError{Host: address.Hostname(), Reason: "its robots.txt disallows this page"}
	}
	return nil
}

func (c *Client) fetchRobots(ctx context.Context, origin string) (*robotstxt.RobotsData, error) {
	address, err := url.Parse(origin + robotsPath)
	if err != nil {
		return nil, err
	}
	resp, err := c.get(ctx, address)
	if err != nil {
		return nil, describeNetworkError(address, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= http.StatusInternalServerError {
		return nil, checkResponse(resp)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, nil
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxRobotsSize))
	if err != nil {
		return nil, describeNetworkError(address, err)
	}
	data, err := robotstxt.FromBytes(body)
	if err != nil {
		return nil, nil
	}
	return data, nil
}

func origin(address *url.URL) string {
	return address.Scheme + "://" + address.Host
}
