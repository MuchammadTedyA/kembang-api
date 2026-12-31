# Kembang API

A big ASCII flower that blooms and sways in your terminal. Go standard library only.

```
go run .
curl.exe -N localhost:8080/api/kembang
```

On macOS and Linux use `curl`. In Windows PowerShell, plain `curl` is a different command. Press Ctrl+C to stop.

In a terminal, the server can't see the window size, and a flower bigger than the window scrolls instead of animating. To fit it to the window in PowerShell:

```powershell
$s = $Host.UI.RawUI.WindowSize
$w = [Math]::Min(200, $s.Width); $h = [Math]::Min(80, $s.Height)
curl.exe -N "localhost:8080/api/kembang?w=$w&h=$h"
```

| Param | Range | Default |
|---|---|---|
| `w` | 40-200 columns | 80 |
| `h` | 20-80 rows | 40 |
| `fps` | 1-30 | 15 |
| `frames` | 0-9000; 0 streams for up to 5 minutes, 1 returns a still flower | 0 |
| `color` | `pink`, `red`, `yellow`, `blue` | `pink` |

`GET /healthz` returns `ok`. The server allows 20 streams at once, then answers 503, and 3 per visitor, then answers 429.

It listens on `127.0.0.1:8080`. Set the `ADDR` environment variable to change that, for example `0.0.0.0:8080` to accept other machines. If only `PORT` is set, as on most hosting platforms, it accepts connections from anywhere on that port.

## Deploy on Render

Create a **Web Service** from this repository, set the root directory to `go`, and use these settings:

| Setting | Value |
|---|---|
| Language | Go |
| Build command | `go build -o app .` |
| Start command | `./app` |
| Health check path | `/healthz` |
| Instance type | Free |

Then run `curl -N https://<your-app>.onrender.com/api/kembang` (`curl.exe` in PowerShell). A free service sleeps when nobody uses it, so the first request can take about a minute.
