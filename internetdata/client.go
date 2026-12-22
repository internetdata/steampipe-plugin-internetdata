package internetdata

import (
	"context"
	"net/http"
	"os"

	sdk "github.com/internetdata/sdk-go/v3"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
)

type connectionConfig struct {
	APIKey *string `hcl:"api_key"`
}

// apiKey is the connection's own key, else INTERNETDATA_API_KEY's, else none: the API answers the basics without one.
func apiKey(connection *plugin.Connection) string {
	if connection != nil {
		if config, ok := connection.GetConfig().(connectionConfig); ok && config.APIKey != nil && *config.APIKey != "" {
			return *config.APIKey
		}
	}
	return os.Getenv("INTERNETDATA_API_KEY")
}

const clientCacheKey = "client"

// client is the connection's one SDK client, so every query shares its cache and its connections.
func client(ctx context.Context, d *plugin.QueryData) (*sdk.Client, error) {
	if cached, ok := d.ConnectionCache.Get(ctx, clientCacheKey); ok {
		return cached.(*sdk.Client), nil
	}
	c, err := newClient(apiKey(d.Connection))
	if err != nil {
		return nil, err
	}
	if err := d.ConnectionCache.Set(ctx, clientCacheKey, c); err != nil {
		plugin.Logger(ctx).Warn("internetdata.client", "cache_error", err)
	}
	return c, nil
}

func newClient(key string, opts ...sdk.Option) (*sdk.Client, error) {
	all := []sdk.Option{sdk.WithHTTPClient(&http.Client{Transport: &agentTransport{next: http.DefaultTransport}})}
	if key != "" {
		all = append(all, sdk.WithAPIKey(key))
	}
	return sdk.New(append(all, opts...)...)
}

// agentTransport names the plugin ahead of the SDK in each request's User-Agent.
type agentTransport struct {
	next http.RoundTripper
}

func (t *agentTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	named := req.Clone(req.Context())
	agent := "internetdata-steampipe/" + version
	if sent := req.Header.Get("User-Agent"); sent != "" {
		agent += " " + sent
	}
	named.Header.Set("User-Agent", agent)
	return t.next.RoundTrip(named)
}
