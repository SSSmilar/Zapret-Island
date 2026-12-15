package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig_HasThreeValorantServers(t *testing.T) {
	cfg := DefaultConfig(t.TempDir())
	if len(cfg.ValorantServers) != 3 {
		t.Fatalf("len(ValorantServers) = %d, want 3", len(cfg.ValorantServers))
	}

	want := []struct {
		id     string
		name   string
		region string
		host   string
	}{
		{id: "stockholm", name: "Stockholm", region: "SE", host: "185.76.9.135"},
		{id: "frankfurt", name: "Frankfurt", region: "DE", host: "185.102.219.93"},
		{id: "warsaw", name: "Warsaw", region: "PL", host: "185.246.208.67"},
	}

	for i, w := range want {
		got := cfg.ValorantServers[i]
		if got.ID != w.id || got.Name != w.name || got.Region != w.region || got.Host != w.host {
			t.Fatalf("server[%d] = %+v, want %+v", i, got, w)
		}
	}
}

func TestStoreLoad_MigratesLegacyValorantServersAndPersists(t *testing.T) {
	cases := []struct {
		name    string
		servers []ValorantServer
	}{
		{
			name: "legacy_5_servers_with_london_paris_aws_onet",
			servers: []ValorantServer{
				{ID: "stockholm", Name: "Valorant Stockholm", Region: "SE", Host: "dynamodb.eu-north-1.amazonaws.com", TCPPort: 443},
				{ID: "frankfurt", Name: "Valorant Frankfurt", Region: "DE", Host: "dynamodb.eu-central-1.amazonaws.com", TCPPort: 443},
				{ID: "london", Name: "Valorant London", Region: "UK", Host: "dynamodb.eu-west-2.amazonaws.com", TCPPort: 443},
				{ID: "warsaw", Name: "Valorant Warsaw", Region: "PL", Host: "www.onet.pl", TCPPort: 443},
				{ID: "paris", Name: "Valorant Paris", Region: "FR", Host: "dynamodb.eu-west-3.amazonaws.com", TCPPort: 443},
			},
		},
		{
			name: "legacy_3_servers_with_london_and_riot_direct_ip",
			servers: []ValorantServer{
				{ID: "stockholm", Name: "Stockholm", Region: "SE", Host: "162.249.72.1", TCPPort: 443, Note: "Riot Direct"},
				{ID: "frankfurt", Name: "Frankfurt", Region: "DE", Host: "185.40.64.1", TCPPort: 443},
				{ID: "london", Name: "London", Region: "UK", Host: "192.207.0.1", TCPPort: 443},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			legacy := DefaultConfig(dir)
			legacy.LastStrategy = "general (ALT9).bat"
			legacy.ZapretDir = `C:\FIx2`
			legacy.ValorantServers = tc.servers

			raw, err := json.MarshalIndent(legacy, "", "  ")
			if err != nil {
				t.Fatalf("MarshalIndent: %v", err)
			}
			cfgPath := filepath.Join(dir, "config.json")
			if err := os.WriteFile(cfgPath, raw, 0o644); err != nil {
				t.Fatalf("WriteFile: %v", err)
			}

			store := NewStore(dir)
			loaded, err := store.Load()
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if loaded.LastStrategy != "general (ALT9).bat" || loaded.ZapretDir != `C:\FIx2` {
				t.Fatalf("user fields overwritten: %+v", loaded)
			}
			if len(loaded.ValorantServers) != 3 {
				t.Fatalf("migrated len = %d, want 3", len(loaded.ValorantServers))
			}
			if loaded.ValorantServers[0].Host != "185.76.9.135" ||
				loaded.ValorantServers[1].Host != "185.102.219.93" ||
				loaded.ValorantServers[2].Host != "185.246.208.67" {
				t.Fatalf("unexpected migrated servers: %+v", loaded.ValorantServers)
			}

			// Verify config.json on disk was updated with the migrated servers.
			diskRaw, err := os.ReadFile(cfgPath)
			if err != nil {
				t.Fatalf("ReadFile: %v", err)
			}
			var onDisk Config
			if err := json.Unmarshal(diskRaw, &onDisk); err != nil {
				t.Fatalf("Unmarshal disk: %v", err)
			}
			if len(onDisk.ValorantServers) != 3 || onDisk.ValorantServers[2].Host != "185.246.208.67" {
				t.Fatalf("disk config not migrated: %+v", onDisk.ValorantServers)
			}
		})
	}
}
