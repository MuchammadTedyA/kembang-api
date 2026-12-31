# Kembang API

A big ASCII flower that blooms and sways in your terminal, with "Happy New Year 2027!" popping up out of it as it opens. Built for Vercel, with no dependencies.

```
curl -N https://<your-app>.vercel.app/api/kembang
```

In Windows PowerShell use `curl.exe`, because plain `curl` is a different command. Press Ctrl+C to stop.

| Param | Range | Default |
|---|---|---|
| `w` | 40-120 columns | 80 |
| `h` | 20-50 rows | 24 |
| `fps` | 1-24 | 15 |
| `frames` | 0-720; 0 streams for 30 seconds, the longest allowed, 1 returns a still flower | 0 |
| `color` | `pink`, `red`, `yellow`, `blue` | `pink` |

The default size fits a new terminal window on Windows, macOS and Linux (80x24 or bigger). The server can't see your window size, and a flower taller than the window scrolls instead of animating. For a bigger flower, maximize the window and pass a bigger `h`, for example `?w=120&h=50`.

## Run it on your computer

Needs Node 24.

```
npm run dev
curl -N localhost:3000/api/kembang
npm test
```

## Files

- `lib/flower.js` draws one frame.
- `api/kembang.js` is the API that Vercel runs.
- `dev.js` runs the API locally.
- `go/` holds the original Go version. Vercel ignores it.
