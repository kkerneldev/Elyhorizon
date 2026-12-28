# ELYHorizon cosmetics service

Small Go service for Ely.by multiplayer cosmetics. It relays public Horizon catalogue and item requests, verifies Ely.by joins, grants every public catalogue item to each signed-in account, and publishes equipped outfits through Horizon's `/v1/worn` format. Its outfit state is one JSON file; sessions expire in memory. Purchases and upstream account writes are outside the service.

```sh
go test ./...
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o elyhorizon-cosmetics .
./elyhorizon-cosmetics -listen 127.0.0.1:8090 -trial-item acorn_cable_beanie -state /var/lib/elyhorizon-cosmetics/outfits.json
```

Use `GOARCH=arm64` for an ARM VPS. Create the state directory with write access for the service user. Put an HTTPS reverse proxy in front of the loopback address. `GET /healthz` returns `204` when the process is serving requests.

ELYHorizon selects its hosted service for Ely.by accounts and passes its URL to the game. Set `HORIZON_COSMETICS_API` to an HTTPS proxy URL to test another deployment, or `HORIZON_COSMETICS_ELY=0` to browse without syncing. Use a Minecraft server that preserves Ely.by profile UUIDs for the multiplayer trial. Service tokens grant access to this service alone.
