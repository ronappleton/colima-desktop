# Container Desktop

macOS tray app that provides a Docker Desktop-style dashboard for both Docker Desktop and Colima.

## Highlights
- Tray app + native dashboard window
- Docker Desktop and Colima context support
- Containers, images, volumes, logs, exec, environment
- Bulk actions, sorting, and filters
- Undo for destructive actions

## Screenshots

### Overview
![Overview](docs/screenshots/overview.svg)

### Containers
![Containers](docs/screenshots/containers.svg)

### Images
![Images](docs/screenshots/images.svg)

### Volumes
![Volumes](docs/screenshots/volumes.svg)

### Logs
![Logs](docs/screenshots/logs.svg)

### Exec
![Exec](docs/screenshots/exec.svg)

### Environment
![Environment](docs/screenshots/environment.svg)

### Maintenance
![Maintenance](docs/screenshots/maintenance.svg)

### Settings
![Settings](docs/screenshots/settings.svg)

## Development
1. Install Wails v3 CLI and verify:
   - `go install github.com/wailsapp/wails/v3/cmd/wails3@latest`
   - `wails3 doctor`
2. Install frontend dependencies:
   - `cd frontend && npm install`
3. Build frontend assets:
   - `npm run build`
4. Run the app:
   - `wails3 dev`

## Notes
- Engine selection is backed by Docker contexts (e.g., `default`, `colima`).
- Colima control uses the `colima` CLI and Docker operations use the `docker` CLI.
- Autostart uses a macOS login item; it requires running from a `.app` bundle.
- App icon lives at `/Volumes/RonExternal/colima-desktop/assets/appicon.icns` and tray icon at `/Volumes/RonExternal/colima-desktop/assets/trayTemplate.png`.

## Screenshot Refresh
Run:
```
node scripts/refresh_screenshots.js
```
