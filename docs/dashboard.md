# Fynx Dashboard

The Fynx Dashboard is a built-in web interface for monitoring and testing your content classification engine in real-time.

## Features

- **Live Metrics**: Monitor total requests, processing volume, and average latency.
- **Pack Monitoring**: View loaded policy packs, their versions, and rule counts.
- **Classification Playground**: Test classification rules against any text with instant feedback.
- **Evidence Explorer**: Interactive view of classification evidence and text spans.
- **API Examples**: Instant copy-paste code snippets for cURL, Python, and Node.js.

## Enabling the Dashboard

The dashboard is disabled by default for security. To enable it, set the `FYNX_ENABLE_DASHBOARD` environment variable:

```bash
export FYNX_ENABLE_DASHBOARD=true
./bin/fynx-server
```

Once enabled, the dashboard is accessible at:
`http://localhost:8080/dashboard`

## Playground Usage

1. Enter text in the **Classification Playground** text area.
2. (Optional) Check **Include matched text** to see highlighed spans.
3. Click **Classify**.
4. Results will appear in the output area, including hierarchical labels and detailed evidence.

## Security Considerations

> [!WARNING]
> The dashboard does not include built-in authentication in this version. 
> It is recommended to use an authentication proxy (like Nginx with Basic Auth) or keep it internal to your network.

## Integration

The dashboard uses the same standard API endpoints as your applications:
- `/metrics` for live stats.
- `/v1/packs` for pack information.
- `/v1/classify` for testing.
