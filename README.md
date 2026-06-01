# Ahadi WorldPop Dashboard

Ahadi is a small Go dashboard and data pipeline for WorldPop 2025 age-sex population rasters in Kenya and Uganda. The pipeline downloads WorldPop GeoTIFFs and GADM 4.1 ADM2 boundaries, aggregates population by country, age group, sex, and district, then serves a responsive dashboard with Echo, templ, Tailwind CSS, daisyUI, Unpoly, and ECharts.

<video src="dashboard.mp4" width="320" height="240" controls></video>

## Requirements

- Go 1.26+
- GDAL command-line tools: `gdalinfo`, `gdal_rasterize`, `gdal_translate`, `ogr2ogr`
- Deno 2+ for CSS and JavaScript builds

## Run the Dashboard

```bash
go run ./cmd/ahadi serve -addr :8080
```

Open `http://localhost:8080`.

The repository can include `data/processed/dashboard.json` and the simplified map files under `data/processed/maps/`, so the web dashboard can run without downloading or processing the raw rasters first.

## Regenerate Processed Data

```bash
go tool templ generate
cd frontend/development && deno task build:css && deno task build:js
cd ../..
go run ./cmd/ahadi pipeline
go run ./cmd/ahadi serve -addr :8080
```

The pipeline writes raw downloads to `data/raw/`, cache files to `data/cache/`, and dashboard outputs to `data/processed/`. Raw and cache files stay ignored; the compact dashboard JSON and map GeoJSON are allowed in git for web-only review.

## Docker

```bash
docker build -t ahadi .
docker run --rm -p 8080:8080 ahadi
```

The image only serves the dashboard. It does not run the raster pipeline and does not need GDAL at runtime. If `data/processed/dashboard.json` is missing from the build context, the container still starts and shows the same warning page as the local server.

## Useful Commands

```bash
make assets      # templ, CSS, and JS
make pipeline    # download and aggregate data
make serve       # run the dashboard
make test        # run Go tests
make lint        # run golangci-lint v2
make docker-build
```

## Approach

The Go pipeline generates the expected WorldPop URLs for Kenya and Uganda, downloads files idempotently with a manifest, prepares GADM ADM2 GeoJSON with stable `zone_id` values, and delegates raster alignment and cell extraction to GDAL. The dashboard reads a compact processed JSON dataset and uses server-rendered templ views with small API endpoints for charts and maps.

## AI Use Disclosure

I used OpenAI Codex, GPT-5.5, as a coding and research assistant while keeping the project direction, review, and final decisions under my control. The interaction helped me reason through GeoTIFF and GADM concepts, map my local GDAL CLI tools (`gdalinfo`, `gdal_rasterize`, `gdal_translate`, `ogr2ogr`) into a reproducible flow, and bootstrap pieces of the Go/Echo/templ dashboard from my preferred stack and assessment plan.

I reviewed the generated code, ran the pipeline locally, checked the processed outputs and UI behavior, and adjusted the implementation around practical choices such as keeping raw data out of git, and tracking the compact processed dashboard JSON for review.
