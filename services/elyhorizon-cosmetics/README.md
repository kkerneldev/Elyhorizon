# ELYHorizon cosmetics service

Small Go service for an Ely.by multiplayer trial. It relays public Horizon catalogue and item requests, verifies Ely.by joins, and publishes outfits through Horizon's `/v1/worn` format. The trial grants one configured item through **this service**. Its outfit state is one JSON file; sessions expire in memory. Purchases and upstream account writes are outside the trial.

```sh
go test ./...
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o elyhorizon-cosmetics .
./elyhorizon-cosmetics -listen 127.0.0.1:8090 -trial-item acorn_cable_beanie -state /var/lib/elyhorizon-cosmetics/outfits.json
```

Use `GOARCH=arm64` for an ARM VPS. Create the state directory with write access for the service user. Put an HTTPS reverse proxy in front of the loopback address. `GET /healthz` returns `204` when the process is serving requests.

Set `HORIZON_COSMETICS_API` to the HTTPS proxy URL on both clients. Start the updated launcher with `HORIZON_COSMETICS_ELY=1` to equip through the Ely.by Wardrobe. Without the opt-in, Ely.by continues to use the public preview. Use a Minecraft server that preserves Ely.by profile UUIDs for the multiplayer trial. Service tokens grant access to this service alone.
