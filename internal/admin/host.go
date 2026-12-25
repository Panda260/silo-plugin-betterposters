package admin

import (
	"context"
	"errors"
	"strconv"

	"github.com/Silo-Server/silo-plugin-sdk/pkg/pluginsdk/runtime"
	"github.com/Silo-Server/silo-plugin-sdk/pkg/pluginsdk/runtimehost"
)

// RuntimeHost is the Host backed by the running Silo server.
type RuntimeHost struct {
	PluginID string
}

func client() (*runtimehost.Client, error) {
	if c := runtime.Host(); c != nil {
		return c, nil
	}
	return nil, errors.New("Silo is still starting the plugin, try again in a moment")
}

func (RuntimeHost) BaseURL(ctx context.Context) (string, error) {
	c, err := client()
	if err != nil {
		return "", err
	}
	info, err := c.GetHostInfo(ctx)
	if err != nil {
		return "", err
	}
	if info.InternalBaseURL == "" {
		return "", errors.New("Silo did not report its address")
	}
	return info.InternalBaseURL, nil
}

func (h RuntimeHost) InstallationID(ctx context.Context) (string, error) {
	c, err := client()
	if err != nil {
		return "", err
	}
	plugins, err := c.ListInstalledPlugins(ctx)
	if err != nil {
		return "", err
	}
	for _, p := range plugins {
		if p.GetPluginId() == h.PluginID {
			return strconv.FormatInt(p.GetInstallationId(), 10), nil
		}
	}
	return "", errors.New("Silo does not list this plugin as installed")
}

func (RuntimeHost) ReadState(ctx context.Context, key string) ([]byte, bool, error) {
	c, err := client()
	if err != nil {
		return nil, false, err
	}
	return c.ReadInstanceState(ctx, key)
}

func (RuntimeHost) WriteState(ctx context.Context, key string, value []byte) error {
	c, err := client()
	if err != nil {
		return err
	}
	return c.WriteInstanceState(ctx, key, value)
}
