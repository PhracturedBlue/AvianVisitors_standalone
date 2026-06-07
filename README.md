# Kachō-e Collage Standalone

A standalone bird-collage visualization for [BirdNET-Go](https://github.com/tphakala/birdnet-go).  
Extracted from the [AvianVisitors](https://github.com/Twarner491/AvianVisitors) project — originally a kachō-e overlay for BirdNET-Pi, now adapted to talk directly to BirdNET-Go's REST API.

## Quick Start

1. Edit `config.js` and set `BIRDNET_GO_URL` to your BirdNET-Go instance:
   ```js
   var BIRDNET_GO_URL = 'http://your-pi:8080';
   ```

2. Serve the directory with any HTTP server:
   ```sh
   # Python
   python3 -m http.server 8000
   
   # npx
   npx serve .
   ```

3. Open `http://localhost:8000` in a browser.

## BirdNET-Go CORS Setup

If BirdNET-Go is on a different origin (port/host) from the frontend, you need to enable CORS.  
In BirdNET-Go's config (`config.yaml`), set:

```yaml
webserver:
  cors:
    allowed_origins:
      - "http://localhost:8000"
      - "http://your-frontend-host:port"
```

Or serve both behind a single reverse proxy (nginx / Caddy).

## API Endpoints Used

The frontend calls these BirdNET-Go API v2 endpoints:

| Purpose | Endpoint |
|---|---|
| KPIs | `GET /api/v2/dashboard/kpis` |
| Species summary | `GET /api/v2/analytics/species/summary?start_date=X&end_date=Y` |
| Daily analytics | `GET /api/v2/analytics/time/daily?start_date=X&end_date=Y` |
| Hourly distribution | `GET /api/v2/analytics/time/distribution/hourly` |
| New species | `GET /api/v2/analytics/species/detections/new` |
| Detections list | `GET /api/v2/detections?species=X&sortBy=date_desc` |
| Audio clip | `GET /api/v2/media/audio/:filename` |

## Assets

The kachō-e illustrations are from the AvianVisitors project.  
450+ bundled bird PNGs are in `assets/illustrations/` with 75+ photo cutouts in `assets/cutouts/`.  
Alpha masks (`masks.json`) and dimension data (`dims.json`) for the collage renderer are included.

## Credits

- **AvianVisitors**: [Twarner491/AvianVisitors](https://github.com/Twarner491/AvianVisitors) — original kachō-e overlay for BirdNET-Pi
- **BirdNET-Go**: [tphakala/birdnet-go](https://github.com/tphakala/birdnet-go) — standalone Go server for BirdNET detection
- **BirdNET**: [Cornell Lab of Ornithology](https://birdnet.cornell.edu/) — ML model for bird sound identification
